package domain

import (
	"context"
	"net/http"
	"time"
)

type PaymentStatus string

const (
	StatusPending   PaymentStatus = "pending"
	StatusSucceeded PaymentStatus = "succeeded"
	StatusFailed    PaymentStatus = "failed"
	StatusRefunded  PaymentStatus = "refunded"
	StatusCanceled  PaymentStatus = "canceled"
)

type Order struct {
	ID            string
	Description   string
	Amount        float64 // minor unit (cents / VND)
	Currency      string  // "usd" | "vnd"
	CustomerEmail string
	CreatedAt     time.Time
	PaidAt        *time.Time
}

type Payment struct {
	ID                string
	OrderID           string
	Provider          string // "stripe" | "vnpay"
	ProviderSessionID string
	ProviderPaymentID string
	Amount            float64
	Currency          string
	Status            PaymentStatus
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type CreatePaymentRequest struct {
	OrderID     string
	Amount      float64
	Currency    string
	Description string
	ReturnURL   string
	Metadata    map[string]string
}

type CreatePaymentResponse struct {
	ProviderSessionID string
	RedirectURL       string
}

type PaymentProvider interface {
	Name() string
	CreatePayment(ctx context.Context, req CreatePaymentRequest) (*CreatePaymentResponse, error)
	VerifyWebhook(payload []byte, headers http.Header) (*WebhookEvent, error)
	Refund(ctx context.Context, providerPaymentID string, amount *int64) error
	QueryStatus(ctx context.Context, providerPaymentID string) (PaymentStatus, error)
}

type WebhookEvent struct {
	EventID   string
	EventType string
	SessionID string
	PaymentID string
	Status    PaymentStatus
	RawData   []byte
}
