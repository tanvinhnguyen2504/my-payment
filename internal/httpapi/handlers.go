package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"payment-lab/internal/domain"
	"payment-lab/internal/store"
	"time"

	"github.com/google/uuid"
)

type Handler struct {
	store     *store.Store
	providers map[string]domain.PaymentProvider
}

func New(store *store.Store, providers ...domain.PaymentProvider) *Handler {
	pm := make(map[string]domain.PaymentProvider, len(providers))
	for _, p := range providers {
		pm[p.Name()] = p
	}
	return &Handler{store: store, providers: pm}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /", h.serveFile("web/checkout.html"))
	mux.HandleFunc("GET /result", h.serveFile("web/result.html"))
	mux.HandleFunc("GET /cancel", h.serveFile("web/result.html"))

	mux.HandleFunc("POST /api/checkout", h.CreateCheckout)
	mux.HandleFunc("POST /webhooks/stripe", h.StripeWebhook)
	mux.HandleFunc("GET /return/vnpay", h.VNPayReturn)
	mux.HandleFunc("GET /ipn/vnpay", h.VNPayIPN)
	mux.HandleFunc("POST /admin/refund", h.Refund)
}

func (h *Handler) CreateCheckout(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Provider    string  `json:"provider"`
		Amount      float64 `json:"amount"`
		Currency    string  `json:"currency"`
		Description string  `json:"description"`
		Email       string  `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	provider, ok := h.providers[body.Provider]
	if !ok {
		provider = h.providers["stripe"]
	}

	orderID := uuid.NewString()
	paymentID := uuid.NewString()
	order := &domain.Order{
		ID:            orderID,
		Description:   body.Description,
		Amount:        float64(body.Amount),
		Currency:      body.Currency,
		CustomerEmail: body.Email,
		CreatedAt:     time.Now(),
	}
	if err := h.store.CreateOrder(r.Context(), order); err != nil {
		slog.Error("create order", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	resp, err := provider.CreatePayment(r.Context(), domain.CreatePaymentRequest{
		OrderID:     orderID,
		Amount:      body.Amount,
		Currency:    body.Currency,
		Description: body.Description,
		ReturnURL:   "http://localhost:8888/result",
		Metadata:    map[string]string{"order_id": orderID, "payment_id": paymentID, "ip_addr": r.RemoteAddr},
	})
	if err != nil {
		slog.Error("create payment", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	payment := &domain.Payment{
		ID:                paymentID,
		OrderID:           orderID,
		Provider:          provider.Name(),
		ProviderSessionID: resp.ProviderSessionID,
		Amount:            float64(body.Amount),
		Currency:          body.Currency,
		Status:            domain.StatusPending,
		CreatedAt:         time.Now(),
	}
	if err := h.store.CreatePayment(r.Context(), payment); err != nil {
		slog.Error("create payment record", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"url": resp.RedirectURL})
}

func (h *Handler) StripeWebhook(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read body", http.StatusBadRequest)
		return
	}
	provider := h.providers["stripe"]
	ev, err := provider.VerifyWebhook(payload, r.Header)
	if err != nil {
		slog.Error("stripe webhook verify", "err", err)
		http.Error(w, "invalid signature", http.StatusBadRequest)
		return
	}

	inserted, err := h.store.InsertWebhookEvent(r.Context(), "stripe", ev.EventID, ev.EventType, payload)
	if err != nil || !inserted {
		w.WriteHeader(http.StatusOK) // duplicate or error — ack anyway
		return
	}

	if ev.PaymentID != "" {
		p, err := h.store.GetPaymentByPaymentIndentId(r.Context(), "stripe", ev.PaymentID)
		if err != nil {
			slog.Error("lookup payment by payment intent", "payment_id", ev.PaymentID, "err", err)
			w.WriteHeader(http.StatusOK)
			return
		}
		h.store.UpdatePaymentStatus(r.Context(), p.ID, ev.Status, ev.PaymentID)
		if ev.Status == domain.StatusSucceeded {
			h.store.MarkOrderPaid(r.Context(), p.OrderID)
		}
	} else if ev.SessionID != "" {
		p, err := h.store.GetPaymentBySessionID(r.Context(), "stripe", ev.SessionID)
		if err != nil {
			slog.Error("lookup payment by session", "session_id", ev.SessionID, "err", err)
			w.WriteHeader(http.StatusOK)
			return
		}
		h.store.UpdatePaymentStatus(r.Context(), p.ID, ev.Status, ev.PaymentID)
		if ev.Status == domain.StatusSucceeded {
			h.store.MarkOrderPaid(r.Context(), p.OrderID)
		}
	}
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) VNPayReturn(w http.ResponseWriter, r *http.Request) {
	// Front-channel: show UI only, do not update DB here.
	http.ServeFile(w, r, "web/result.html")
}

func (h *Handler) VNPayIPN(w http.ResponseWriter, r *http.Request) {
	provider := h.providers["vnpay"]
	rawQuery := []byte(r.URL.RawQuery)
	ev, err := provider.VerifyWebhook(rawQuery, r.Header)
	if err != nil {
		respondVNPay(w, "97", "Invalid signature")
		return
	}

	inserted, err := h.store.InsertWebhookEvent(r.Context(), "vnpay", ev.EventID, ev.EventType, rawQuery)
	if err != nil || !inserted {
		respondVNPay(w, "00", "Confirm Success") // duplicate — ack
		return
	}

	p, err := h.store.GetPaymentBySessionID(r.Context(), "vnpay", ev.SessionID)
	if err != nil {
		respondVNPay(w, "01", "Order not found")
		return
	}
	h.store.UpdatePaymentStatus(r.Context(), p.ID, ev.Status, ev.PaymentID)
	if ev.Status == domain.StatusSucceeded {
		h.store.MarkOrderPaid(r.Context(), p.OrderID)
	}
	respondVNPay(w, "00", "Confirm Success")
}

func (h *Handler) Refund(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ProviderPaymentID string `json:"provider_payment_id"`
		Provider          string `json:"provider"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	provider, ok := h.providers[body.Provider]
	if !ok {
		http.Error(w, "unknown provider", http.StatusBadRequest)
		return
	}
	if err := provider.Refund(r.Context(), body.ProviderPaymentID, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func (h *Handler) serveFile(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, path)
	}
}

func respondVNPay(w http.ResponseWriter, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"RspCode": code, "Message": msg})
}
