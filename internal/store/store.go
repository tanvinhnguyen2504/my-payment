package store

import (
	"context"
	"payment-lab/internal/domain"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type orderModel struct {
	ID            string `gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
	Description   string
	Amount        float64
	Currency      string
	CustomerEmail string
	CreatedAt     time.Time
	PaidAt        *time.Time
}

func (orderModel) TableName() string { return "orders" }

type paymentModel struct {
	ID                string `gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
	OrderID           string
	Provider          string
	ProviderSessionID string
	ProviderPaymentID string
	Amount            float64
	Currency          string
	Status            domain.PaymentStatus
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (paymentModel) TableName() string { return "payments" }

type webhookEventModel struct {
	ID          string `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Provider    string
	EventID     string
	EventType   string
	Payload     []byte
	ProcessedAt time.Time
}

func (webhookEventModel) TableName() string { return "webhook_events" }

type Store struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) CreateOrder(ctx context.Context, o *domain.Order) error {
	return s.db.WithContext(ctx).Create(&orderModel{
		ID:            o.ID,
		Description:   o.Description,
		Amount:        o.Amount,
		Currency:      o.Currency,
		CustomerEmail: o.CustomerEmail,
		CreatedAt:     o.CreatedAt,
	}).Error
}

func (s *Store) CreatePayment(ctx context.Context, p *domain.Payment) error {
	return s.db.WithContext(ctx).Create(&paymentModel{
		ID:                p.ID,
		OrderID:           p.OrderID,
		Provider:          p.Provider,
		ProviderSessionID: p.ProviderSessionID,
		Amount:            p.Amount,
		Currency:          p.Currency,
		Status:            p.Status,
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.CreatedAt,
	}).Error
}

func (s *Store) UpdatePaymentStatus(ctx context.Context, paymentID string, status domain.PaymentStatus, providerPaymentID string) error {
	return s.db.WithContext(ctx).
		Model(&paymentModel{}).
		Where("id = ?", paymentID).
		Updates(map[string]any{
			"status":              status,
			"provider_payment_id": providerPaymentID,
			"updated_at":          time.Now(),
		}).Error
}

func (s *Store) MarkOrderPaid(ctx context.Context, orderID string) error {
	return s.db.WithContext(ctx).
		Model(&orderModel{}).
		Where("id = ?", orderID).
		Update("paid_at", time.Now()).Error
}

// InsertWebhookEvent inserts an event; returns (true, nil) if inserted, (false, nil) if duplicate.
func (s *Store) InsertWebhookEvent(ctx context.Context, provider, eventID, eventType string, payload []byte) (bool, error) {
	result := s.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&webhookEventModel{
			Provider:    provider,
			EventID:     eventID,
			EventType:   eventType,
			Payload:     payload,
			ProcessedAt: time.Now(),
		})
	return result.RowsAffected > 0, result.Error
}

func (s *Store) GetPaymentBySessionID(ctx context.Context, provider, sessionID string) (*domain.Payment, error) {
	var m paymentModel
	err := s.db.WithContext(ctx).
		Where("provider = ? AND provider_session_id = ?", provider, sessionID).
		First(&m).Error
	if err != nil {
		return nil, err
	}
	return &domain.Payment{
		ID:                m.ID,
		OrderID:           m.OrderID,
		Provider:          m.Provider,
		ProviderSessionID: m.ProviderSessionID,
		ProviderPaymentID: m.ProviderPaymentID,
		Amount:            m.Amount,
		Currency:          m.Currency,
		Status:            m.Status,
	}, nil
}

func (s *Store) GetPaymentByPaymentIndentId(ctx context.Context, provider string, paymentIndentId string) (*domain.Payment, error) {
	var m paymentModel
	err := s.db.WithContext(ctx).
		Where("provider = ? AND provider_payment_id = ?", provider, paymentIndentId).
		First(&m).Error
	if err != nil {
		return nil, err
	}
	return &domain.Payment{
		ID:                m.ID,
		OrderID:           m.OrderID,
		Provider:          m.Provider,
		ProviderSessionID: m.ProviderSessionID,
		ProviderPaymentID: m.ProviderPaymentID,
		Amount:            m.Amount,
		Currency:          m.Currency,
		Status:            m.Status,
	}, nil
}

// func (s *Store) PendingOlderThan(ctx context.Context, d time.Duration) ([]*domain.Payment, error) {
// 	var models []paymentModel
// 	err := s.db.WithContext(ctx).
// 		Where("status = ? AND created_at < NOW() - ?::interval", domain.StatusPending, d.String()).
// 		Find(&models).Error
// 	if err != nil {
// 		return nil, err
// 	}
// 	payments := make([]*domain.Payment, len(models))
// 	for i, m := range models {
// 		payments[i] = &domain.Payment{
// 			ID:                m.ID,
// 			OrderID:           m.OrderID,
// 			Provider:          m.Provider,
// 			ProviderPaymentID: m.ProviderPaymentID,
// 			Amount:            m.Amount,
// 			Currency:          m.Currency,
// 			Status:            m.Status,
// 		}
// 	}
// 	return payments, nil
// }
