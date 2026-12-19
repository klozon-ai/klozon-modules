package commerce

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	store "github.com/klozon-ai/klozon/service"
)

// PaymentIntentRequest represents parameters to initiate a payment with a PaymentProvider.
type PaymentIntentRequest struct {
	OrderID   string
	OrderNo   string
	Site      string
	Amount    float64
	Currency  string
	PaymentID string
}

// PaymentIntentResult represents the provider's response when creating a payment intent.
type PaymentIntentResult struct {
	CodeURL      string
	Provider     string `json:"provider"`
	ProviderTxID string `json:"providerTxId"`
	Status       string `json:"status"`
}

// PaymentProvider defines the pluggable payment gateway contract.
type PaymentProvider interface {
	Name() string
	CreateIntent(ctx context.Context, req PaymentIntentRequest) (*PaymentIntentResult, error)
}

// MockPaymentProvider is an in-process mock payment provider for development and tests.
type MockPaymentProvider struct{}

// NewMockPaymentProvider returns a new MockPaymentProvider.
func NewMockPaymentProvider() *MockPaymentProvider {
	return &MockPaymentProvider{}
}

func (m *MockPaymentProvider) Name() string {
	return "mock"
}

func (m *MockPaymentProvider) CreateIntent(_ context.Context, req PaymentIntentRequest) (*PaymentIntentResult, error) {
	return &PaymentIntentResult{
		Provider:     m.Name(),
		ProviderTxID: fmt.Sprintf("mock_tx_%s", uuid.NewString()[:8]),
		Status:       "pending",
	}, nil
}

// Payment represents a Track B payment record.
type Payment struct {
	QRCode       string  `json:"qrCode,omitempty"`
	CodeURL      string  `json:"codeUrl,omitempty"`
	ID           string  `json:"id"`
	OrderID      string  `json:"orderId"`
	Site         string  `json:"site"`
	Provider     string  `json:"provider"`
	ProviderTxID string  `json:"providerTxId"`
	Status       string  `json:"status"`
	Amount       float64 `json:"amount"`
	Currency     string  `json:"currency"`
	PaidAt       *string `json:"paidAt,omitempty"`
	CreatedAt    string  `json:"createdAt"`
	UpdatedAt    string  `json:"updatedAt"`
}

// WebhookResult describes the outcome of a payment webhook callback.
type WebhookResult struct {
	Payment    *Payment `json:"payment"`
	Idempotent bool     `json:"idempotent"`
}

// CreatePayment initiates a payment record for an unpaid pending order.
func CreatePayment(ctx context.Context, db store.DB, provider PaymentProvider, site, userID, orderID string) (*Payment, error) {
	site = normalizeSite(site)
	if provider == nil {
		return nil, ErrInvalidState
	}
	if w, ok := provider.(*WeChat); ok {
		return nativePayment(ctx, db, w, site, userID, orderID)
	}

	var orderNo, orderStatus, currency string
	var totalAmount float64
	err := db.QueryRowContext(ctx,
		`SELECT order_no, status, currency, total_amount
		 FROM svc_shop_orders WHERE id = ? AND site = ? AND user_id = ?`,
		orderID, site, userID,
	).Scan(&orderNo, &orderStatus, &currency, &totalAmount)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: order not found", ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("query order: %w", err)
	}
	if orderStatus != "pending" {
		return nil, fmt.Errorf("%w: order status is %q, expected pending", ErrInvalidState, orderStatus)
	}

	paymentID := uuid.NewString()
	intent, err := provider.CreateIntent(ctx, PaymentIntentRequest{
		OrderID:   orderID,
		OrderNo:   orderNo,
		Site:      site,
		Amount:    totalAmount,
		Currency:  currency,
		PaymentID: paymentID,
	})
	if err != nil {
		return nil, fmt.Errorf("create payment intent: %w", err)
	}

	now := db.Dialect().FormatTime(time.Now())
	_, err = db.ExecContext(ctx,
		`INSERT INTO svc_shop_payments (id, order_id, site, provider, provider_tx_id, status, amount, currency, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, 'pending', ?, ?, ?, ?)`,
		paymentID, orderID, site, intent.Provider, intent.ProviderTxID, totalAmount, currency, now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("insert payment: %w", err)
	}

	return &Payment{
		ID:           paymentID,
		OrderID:      orderID,
		Site:         site,
		Provider:     intent.Provider,
		ProviderTxID: intent.ProviderTxID,
		Status:       "pending",
		Amount:       totalAmount,
		Currency:     currency,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

// HandlePaymentWebhook idempotently applies a payment status transition and updates the order & outbox in one transaction.
func HandlePaymentWebhook(ctx context.Context, db store.DB, site, paymentID, targetStatus, providerTxID string) (*WebhookResult, error) {
	site = normalizeSite(site)
	if paymentID == "" {
		return nil, fmt.Errorf("%w: paymentId is required", ErrInvalidInput)
	}
	if targetStatus != "paid" && targetStatus != "failed" {
		return nil, fmt.Errorf("%w: unsupported webhook status %q", ErrInvalidInput, targetStatus)
	}

	tx, err := db.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var p Payment
	var paidAt sql.NullString
	err = tx.QueryRowContext(ctx,
		`SELECT id, order_id, site, provider, provider_tx_id, status, amount, currency, paid_at, created_at, updated_at
		 FROM svc_shop_payments WHERE id = ? AND site = ?`,
		paymentID, site,
	).Scan(&p.ID, &p.OrderID, &p.Site, &p.Provider, &p.ProviderTxID, &p.Status, &p.Amount, &p.Currency, &paidAt, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: payment not found", ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("query payment: %w", err)
	}
	if paidAt.Valid {
		p.PaidAt = &paidAt.String
	}

	// Idempotent short-circuit if the payment is already in the target terminal state.
	if p.Status == targetStatus || p.Status == "refunded" && targetStatus == "paid" {
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return &WebhookResult{Payment: &p, Idempotent: true}, nil
	}
	if p.Status != "pending" {
		return nil, fmt.Errorf("%w: payment %q already in state %q", ErrInvalidState, p.ID, p.Status)
	}

	now := db.Dialect().FormatTime(time.Now())
	if providerTxID != "" {
		p.ProviderTxID = providerTxID
	}
	p.Status = targetStatus
	p.UpdatedAt = now
	if targetStatus == "paid" {
		p.PaidAt = &now
	}

	// Optimistic lock on status='pending' prevents duplicate outbox events under concurrent webhooks.
	res, err := tx.ExecContext(ctx,
		`UPDATE svc_shop_payments SET status = ?, provider_tx_id = ?, paid_at = ?, updated_at = ? WHERE id = ? AND status = 'pending'`,
		p.Status, p.ProviderTxID, p.PaidAt, p.UpdatedAt, p.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("update payment: %w", err)
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		// Another concurrent transaction already transitioned this payment.
		var currentStatus string
		if err := tx.QueryRowContext(ctx, `SELECT status FROM svc_shop_payments WHERE id = ?`, p.ID).Scan(&currentStatus); err != nil {
			return nil, fmt.Errorf("re-check payment status: %w", err)
		}
		if currentStatus == targetStatus {
			if err := tx.Commit(); err != nil {
				return nil, err
			}
			return &WebhookResult{Payment: &p, Idempotent: true}, nil
		}
		return nil, fmt.Errorf("%w: payment %q already in state %q", ErrInvalidState, p.ID, currentStatus)
	}

	if targetStatus == "paid" {
		orderRes, err := tx.ExecContext(ctx,
			`UPDATE svc_shop_orders SET status = 'paid', updated_at = ? WHERE id = ? AND status IN ('pending','closing')`,
			now, p.OrderID)
		if err != nil {
			return nil, fmt.Errorf("update order status: %w", err)
		}
		if n, err := orderRes.RowsAffected(); err != nil || n != 1 {
			return nil, ErrInvalidState
		}
	}

	if err := insertOutboxTx(ctx, tx, "payment."+targetStatus, site, "payment", p.ID, map[string]any{
		"orderId":      p.OrderID,
		"paymentId":    p.ID,
		"providerTxId": p.ProviderTxID,
		"amount":       p.Amount,
		"currency":     p.Currency,
	}); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit webhook tx: %w", err)
	}
	return &WebhookResult{Payment: &p, Idempotent: false}, nil
}
