package stripeprovider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"payment-lab/internal/domain"

	"github.com/stripe/stripe-go/v79"
	"github.com/stripe/stripe-go/v79/checkout/session"
	"github.com/stripe/stripe-go/v79/paymentintent"
	"github.com/stripe/stripe-go/v79/refund"
	"github.com/stripe/stripe-go/v79/webhook"
)

type Provider struct {
	webhookSecret string
}

func New(secretKey, webhookSecret string) *Provider {
	stripe.Key = secretKey
	return &Provider{webhookSecret: webhookSecret}
}

func (p *Provider) Name() string { return "stripe" }

func (p *Provider) CreatePayment(ctx context.Context, req domain.CreatePaymentRequest) (*domain.CreatePaymentResponse, error) {
	params := &stripe.CheckoutSessionParams{
		Mode: stripe.String(string(stripe.CheckoutSessionModePayment)),
		LineItems: []*stripe.CheckoutSessionLineItemParams{{
			PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
				Currency:   stripe.String(req.Currency),
				UnitAmount: stripe.Int64(int64(req.Amount)),
				ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
					Name: stripe.String(req.Description),
				},
			},
			Quantity: stripe.Int64(1),
		}},
		SuccessURL: stripe.String(req.ReturnURL + "?session_id={CHECKOUT_SESSION_ID}"),
		CancelURL:  stripe.String("http://localhost:8888/cancel"),
		Metadata:   req.Metadata,
	}
	sess, err := session.New(params)
	if err != nil {
		return nil, err
	}
	return &domain.CreatePaymentResponse{
		ProviderSessionID: sess.ID,
		RedirectURL:       sess.URL,
	}, nil
}

func (p *Provider) VerifyWebhook(payload []byte, headers http.Header) (*domain.WebhookEvent, error) {
	sig := headers.Get("Stripe-Signature")
	ev, err := webhook.ConstructEventWithOptions(payload, sig, p.webhookSecret,
		webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true})
	if err != nil {
		return nil, fmt.Errorf("signature verification failed: %w", err)
	}

	we := &domain.WebhookEvent{
		EventID:   ev.ID,
		EventType: string(ev.Type),
		RawData:   ev.Data.Raw,
	}

	switch ev.Type {
	case "checkout.session.completed":
		var sess stripe.CheckoutSession
		if err := json.Unmarshal(ev.Data.Raw, &sess); err != nil {
			return nil, err
		}
		we.SessionID = sess.ID
		if sess.PaymentIntent != nil {
			we.PaymentID = sess.PaymentIntent.ID
		}
		we.Status = domain.StatusSucceeded

	case "payment_intent.payment_failed":
		var pi stripe.PaymentIntent
		if err := json.Unmarshal(ev.Data.Raw, &pi); err != nil {
			return nil, err
		}
		we.PaymentID = pi.ID
		we.Status = domain.StatusFailed

	case "charge.refunded":
		var ch stripe.Charge
		if err := json.Unmarshal(ev.Data.Raw, &ch); err != nil {
			return nil, err
		}
		if ch.PaymentIntent != nil {
			we.PaymentID = ch.PaymentIntent.ID
		}
		we.Status = domain.StatusRefunded
	}
	return we, nil
}

func (p *Provider) Refund(ctx context.Context, providerPaymentID string, amount *int64) error {
	params := &stripe.RefundParams{
		PaymentIntent: stripe.String(providerPaymentID),
	}
	if amount != nil {
		params.Amount = amount
	}
	_, err := refund.New(params)
	return err
}

func (p *Provider) QueryStatus(ctx context.Context, providerPaymentID string) (domain.PaymentStatus, error) {
	pi, err := paymentintent.Get(providerPaymentID, nil)
	if err != nil {
		return "", err
	}
	switch pi.Status {
	case stripe.PaymentIntentStatusSucceeded:
		return domain.StatusSucceeded, nil
	case stripe.PaymentIntentStatusCanceled:
		return domain.StatusCanceled, nil
	default:
		return domain.StatusPending, nil
	}
}
