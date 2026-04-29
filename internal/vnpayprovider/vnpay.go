package vnpayprovider

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"payment-lab/internal/domain"
	"sort"
	"strings"
	"time"
)

var vnLoc, _ = time.LoadLocation("Asia/Ho_Chi_Minh")

type Provider struct {
	tmnCode    string
	hashSecret string
	paymentURL string
	returnURL  string
}

func New(tmnCode, hashSecret, paymentURL, returnURL string) *Provider {
	return &Provider{
		tmnCode:    tmnCode,
		hashSecret: hashSecret,
		paymentURL: paymentURL,
		returnURL:  returnURL,
	}
}

func (p *Provider) Name() string { return "vnpay" }

func (p *Provider) CreatePayment(_ context.Context, req domain.CreatePaymentRequest) (*domain.CreatePaymentResponse, error) {
	now := time.Now().In(vnLoc)
	params := map[string]string{
		"vnp_Version":    "2.1.0",
		"vnp_Command":    "pay",
		"vnp_TmnCode":    p.tmnCode,
		"vnp_Amount":     fmt.Sprintf("%d", req.Amount*100),
		"vnp_CurrCode":   "VND",
		"vnp_TxnRef":     req.Metadata["payment_id"],
		"vnp_OrderInfo":  req.Description,
		"vnp_OrderType":  "other",
		"vnp_Locale":     "vn",
		"vnp_ReturnUrl":  p.returnURL,
		"vnp_IpAddr":     req.Metadata["ip_addr"],
		"vnp_CreateDate": now.Format("20060102150405"),
		"vnp_ExpireDate": now.Add(15 * time.Minute).Format("20060102150405"),
	}
	hashData, query := buildCanonical(params)
	sig := hmacSHA512(p.hashSecret, hashData)
	redirectURL := p.paymentURL + "?" + query + "&vnp_SecureHash=" + sig
	return &domain.CreatePaymentResponse{
		ProviderSessionID: params["vnp_TxnRef"],
		RedirectURL:       redirectURL,
	}, nil
}

func (p *Provider) VerifyWebhook(payload []byte, headers http.Header) (*domain.WebhookEvent, error) {
	// VNPay IPN arrives as GET — payload contains the raw query string
	q, err := url.ParseQuery(string(payload))
	if err != nil {
		return nil, err
	}
	if !p.verifySignature(q) {
		return nil, fmt.Errorf("invalid vnpay signature")
	}
	status := domain.StatusFailed
	if q.Get("vnp_ResponseCode") == "00" && q.Get("vnp_TransactionStatus") == "00" {
		status = domain.StatusSucceeded
	}
	return &domain.WebhookEvent{
		EventID:   q.Get("vnp_TransactionNo"),
		EventType: "ipn",
		SessionID: q.Get("vnp_TxnRef"),
		PaymentID: q.Get("vnp_TransactionNo"),
		Status:    status,
		RawData:   payload,
	}, nil
}

func (p *Provider) Refund(_ context.Context, _ string, _ *int64) error {
	return fmt.Errorf("VNPay refund not implemented")
}

func (p *Provider) QueryStatus(_ context.Context, _ string) (domain.PaymentStatus, error) {
	return "", fmt.Errorf("VNPay querydr not implemented")
}

func (p *Provider) verifySignature(q url.Values) bool {
	received := q.Get("vnp_SecureHash")
	clone := make(url.Values)
	for k, v := range q {
		clone[k] = v
	}
	clone.Del("vnp_SecureHash")
	clone.Del("vnp_SecureHashType")
	keys := make([]string, 0, len(clone))
	for k := range clone {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		v := clone.Get(k)
		if v == "" {
			continue
		}
		parts = append(parts, url.QueryEscape(k)+"="+url.QueryEscape(v))
	}
	expected := hmacSHA512(p.hashSecret, strings.Join(parts, "&"))
	return strings.EqualFold(expected, received)
}

func buildCanonical(params map[string]string) (hashData, query string) {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		v := params[k]
		if v == "" {
			continue
		}
		parts = append(parts, url.QueryEscape(k)+"="+url.QueryEscape(v))
	}
	joined := strings.Join(parts, "&")
	return joined, joined
}

func hmacSHA512(secret, data string) string {
	h := hmac.New(sha512.New, []byte(secret))
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}
