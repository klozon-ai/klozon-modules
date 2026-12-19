package commerce

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	store "github.com/klozon-ai/klozon/service"
)

var (
	ErrEmptyCart    = errors.New("cart is empty")
	ErrInvalidState = errors.New("invalid order or payment state")
)

// OrderItem represents an immutable price-snapshotted line item in an order.
type OrderItem struct {
	ID           string  `json:"id"`
	OrderID      string  `json:"orderId"`
	ProductID    string  `json:"productId"`
	ProductSlug  string  `json:"productSlug"`
	ProductTitle string  `json:"productTitle"`
	UnitPrice    float64 `json:"unitPrice"`
	Quantity     int     `json:"quantity"`
	Subtotal     float64 `json:"subtotal"`
}

// Order represents a Track B customer order.
type Order struct {
	ID          string      `json:"id"`
	Carrier     string      `json:"carrier,omitempty"`
	Tracking    string      `json:"tracking,omitempty"`
	OrderNo     string      `json:"orderNo"`
	Site        string      `json:"site"`
	UserID      string      `json:"userId"`
	Status      string      `json:"status"`
	Currency    string      `json:"currency"`
	TotalAmount float64     `json:"totalAmount"`
	CreatedAt   string      `json:"createdAt"`
	UpdatedAt   string      `json:"updatedAt"`
	Items       []OrderItem `json:"items,omitempty"`
}

type CheckoutItem struct {
	ProductSlug string `json:"productSlug"`
	Quantity    int    `json:"quantity"`
	Variant     string `json:"variant,omitempty"`
}
type Checkout struct {
	Items           []CheckoutItem `json:"items"`
	RequestKey      string         `json:"requestKey"`
	CustomerName    string         `json:"customerName"`
	Phone           string         `json:"phone"`
	ShippingAddress string         `json:"shippingAddress"`
}

func cents(price float64) (int64, error) {
	v := price * 100
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 1 || v > 1e10 || math.Abs(math.Round(v)-v) > 0.00001 {
		return 0, fmt.Errorf("%w: invalid price", ErrInvalidInput)
	}
	return int64(math.Round(v)), nil
}

// CreateOrderFromCart creates an order from the user's cart in a single ACID transaction,
// snapshotting published product prices, clearing the cart, and emitting an outbox event.
func CreateOrderFromCart(ctx context.Context, db store.DB, site, userID string) (*Order, error) {
	return CreateOrder(ctx, db, site, userID, Checkout{}, false)
}

func CreateOrder(ctx context.Context, db store.DB, site, userID string, req Checkout, requireStock bool) (*Order, error) {
	site = normalizeSite(site)
	direct := req.Items != nil
	if direct && (len(req.Items) == 0 || len(req.Items) > 100 || strings.TrimSpace(req.RequestKey) == "" || len(req.RequestKey) > 96 || strings.TrimSpace(req.CustomerName) == "" || strings.TrimSpace(req.ShippingAddress) == "" || strings.TrimSpace(req.Phone) == "") {
		return nil, ErrInvalidInput
	}
	if direct {
		sort.Slice(req.Items, func(i, j int) bool { return req.Items[i].ProductSlug < req.Items[j].ProductSlug })
		var existing, original string
		err := db.QueryRowContext(ctx, "SELECT order_id,shipping FROM svc_shop_order_operations WHERE site=? AND user_id=? AND request_key=?", site, userID, req.RequestKey).Scan(&existing, &original)
		if err == nil {
			current, _ := json.Marshal(req)
			if string(current) != original {
				return nil, fmt.Errorf("%w: request key reused with different checkout", ErrInvalidState)
			}
			return GetOrder(ctx, db, site, userID, existing)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}
	tx, err := db.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var cartID string
	lines := req.Items
	if !direct {
		cartLockSQL := `SELECT id FROM svc_shop_carts WHERE site = ? AND user_id = ?`
		if db.Dialect() != store.DialectSQLite {
			// Serialize concurrent checkouts for the same cart on PostgreSQL/MySQL.
			cartLockSQL += ` FOR UPDATE`
		}
		err = tx.QueryRowContext(ctx, cartLockSQL, site, userID).Scan(&cartID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrEmptyCart
		}
		if err != nil {
			return nil, fmt.Errorf("query cart: %w", err)
		}

		cartRows, err := tx.QueryContext(ctx,
			`SELECT product_slug, quantity FROM svc_shop_cart_items WHERE cart_id = ? ORDER BY created_at ASC`,
			cartID,
		)
		if err != nil {
			return nil, fmt.Errorf("query cart items: %w", err)
		}
		for cartRows.Next() {
			var l CheckoutItem
			if err := cartRows.Scan(&l.ProductSlug, &l.Quantity); err != nil {
				cartRows.Close()
				return nil, fmt.Errorf("scan cart item: %w", err)
			}
			lines = append(lines, l)
		}
		if err := cartRows.Err(); err != nil {
			cartRows.Close()
			return nil, err
		}
		cartRows.Close()

		if len(lines) == 0 {
			return nil, ErrEmptyCart
		}

	}
	sort.Slice(lines, func(i, j int) bool { return lines[i].ProductSlug < lines[j].ProductSlug })
	now := db.Dialect().FormatTime(time.Now())
	orderID := uuid.NewString()
	orderNo := fmt.Sprintf("ORD-%s-%s", time.Now().UTC().Format("20060102"), strings.ReplaceAll(orderID, "-", "")[:19])
	currency := "CNY"
	var totalCents int64
	reserved := map[string]int{}
	items := make([]OrderItem, 0, len(lines))

	for i, line := range lines {
		if line.Quantity <= 0 || line.Quantity > 10000 || line.ProductSlug == "" || (i > 0 && lines[i-1].ProductSlug == line.ProductSlug) {
			return nil, ErrInvalidInput
		}

		var prodID, prodTitle, rawPayload string
		err := tx.QueryRowContext(ctx,
			`SELECT id, title, payload FROM contents
			 WHERE site = ? AND type = 'product' AND slug = ? AND status = 'published' AND deleted_at IS NULL`,
			site, line.ProductSlug,
		).Scan(&prodID, &prodTitle, &rawPayload)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: published product %q no longer available", ErrNotFound, line.ProductSlug)
		}
		if err != nil {
			return nil, fmt.Errorf("query product snapshot %q: %w", line.ProductSlug, err)
		}

		var snap struct {
			Price    float64 `json:"price"`
			Currency string  `json:"currency"`
		}
		if err := json.Unmarshal([]byte(rawPayload), &snap); err != nil {
			return nil, fmt.Errorf("decode product %q payload: %w", line.ProductSlug, err)
		}
		unit, err := cents(snap.Price)
		if err != nil {
			return nil, err
		}
		if snap.Currency == "" {
			snap.Currency = "CNY"
		}
		if i == 0 {
			currency = snap.Currency
		}
		if snap.Currency != currency || requireStock && currency != "CNY" {
			return nil, fmt.Errorf("%w: unsupported currency", ErrInvalidInput)
		}
		subtotal := unit * int64(line.Quantity)
		totalCents += subtotal
		if totalCents > 1000000000 {
			return nil, ErrInvalidInput
		}
		res, err := tx.ExecContext(ctx, "UPDATE svc_shop_inventory SET available=available-? WHERE site=? AND product_slug=? AND available>=?", line.Quantity, site, line.ProductSlug, line.Quantity)
		if err != nil {
			return nil, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return nil, err
		}
		if n == 1 {
			reserved[line.ProductSlug] = line.Quantity
		} else {
			var count int
			if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM svc_shop_inventory WHERE site=? AND product_slug=?", site, line.ProductSlug).Scan(&count); err != nil {
				return nil, err
			}
			if requireStock || count != 0 {
				return nil, fmt.Errorf("%w: insufficient inventory", ErrInvalidState)
			}
		}
		items = append(items, OrderItem{
			ID:           uuid.NewString(),
			OrderID:      orderID,
			ProductID:    prodID,
			ProductSlug:  line.ProductSlug,
			ProductTitle: prodTitle,
			UnitPrice:    snap.Price,
			Quantity:     line.Quantity,
			Subtotal:     float64(subtotal) / 100,
		})
	}

	totalAmount := float64(totalCents) / 100
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO svc_shop_orders (id, order_no, site, user_id, status, currency, total_amount, created_at, updated_at)
		 VALUES (?, ?, ?, ?, 'pending', ?, ?, ?, ?)`,
		orderID, orderNo, site, userID, currency, totalAmount, now, now,
	); err != nil {
		return nil, fmt.Errorf("insert order: %w", err)
	}

	for _, it := range items {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO svc_shop_order_items (id, order_id, product_id, product_slug, product_title, unit_price, quantity, subtotal)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			it.ID, it.OrderID, it.ProductID, it.ProductSlug, it.ProductTitle, it.UnitPrice, it.Quantity, it.Subtotal,
		); err != nil {
			return nil, fmt.Errorf("insert order item: %w", err)
		}
	}

	for slug, qty := range reserved {
		if _, err := tx.ExecContext(ctx, "INSERT INTO svc_shop_stock_reservations(order_id,product_slug,quantity) VALUES(?,?,?)", orderID, slug, qty); err != nil {
			return nil, err
		}
	}
	if req.RequestKey == "" || !direct {
		req.RequestKey = orderID
	}
	shipping, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO svc_shop_order_operations(order_id,site,user_id,request_key,shipping) VALUES(?,?,?,?,?)", orderID, site, userID, req.RequestKey, string(shipping)); err != nil {
		return nil, err
	}
	if !direct {
		if _, err := tx.ExecContext(ctx, `DELETE FROM svc_shop_cart_items WHERE cart_id = ?`, cartID); err != nil {
			return nil, fmt.Errorf("clear cart: %w", err)
		}

	}
	if err := insertOutboxTx(ctx, tx, "order.created", site, "order", orderID, map[string]any{
		"orderNo":     orderNo,
		"userId":      userID,
		"totalAmount": totalAmount,
		"currency":    currency,
	}); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit order tx: %w", err)
	}

	return &Order{
		ID:          orderID,
		OrderNo:     orderNo,
		Site:        site,
		UserID:      userID,
		Status:      "pending",
		Currency:    currency,
		TotalAmount: totalAmount,
		CreatedAt:   now,
		UpdatedAt:   now,
		Items:       items,
	}, nil
}

// GetOrder fetches a single order and its items belonging to userID in site.
func GetOrder(ctx context.Context, db store.DB, site, userID, orderID string) (*Order, error) {
	site = normalizeSite(site)
	var o Order
	err := db.QueryRowContext(ctx,
		`SELECT id, order_no, site, user_id, status, currency, total_amount, created_at, updated_at
		 FROM svc_shop_orders WHERE id = ? AND site = ? AND user_id = ?`,
		orderID, site, userID,
	).Scan(&o.ID, &o.OrderNo, &o.Site, &o.UserID, &o.Status, &o.Currency, &o.TotalAmount, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query order: %w", err)
	}

	err = db.QueryRowContext(ctx, "SELECT carrier,tracking FROM svc_shop_order_operations WHERE site=? AND order_id=?", site, orderID).Scan(&o.Carrier, &o.Tracking)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	rows, err := db.QueryContext(ctx,
		`SELECT id, order_id, product_id, product_slug, product_title, unit_price, quantity, subtotal
		 FROM svc_shop_order_items WHERE order_id = ?`,
		o.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("query order items: %w", err)
	}
	defer rows.Close()

	o.Items = make([]OrderItem, 0)
	for rows.Next() {
		var it OrderItem
		if err := rows.Scan(&it.ID, &it.OrderID, &it.ProductID, &it.ProductSlug, &it.ProductTitle, &it.UnitPrice, &it.Quantity, &it.Subtotal); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		o.Items = append(o.Items, it)
	}
	return &o, rows.Err()
}

// ListOrders lists the most recent orders belonging to userID in site (capped at 200).
func ListOrders(ctx context.Context, db store.DB, site, userID string) ([]Order, error) {
	site = normalizeSite(site)
	rows, err := db.QueryContext(ctx,
		`SELECT id, order_no, site, user_id, status, currency, total_amount, created_at, updated_at
		 FROM svc_shop_orders WHERE site = ? AND user_id = ? ORDER BY created_at DESC LIMIT 200`,
		site, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	orders := make([]Order, 0)
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.OrderNo, &o.Site, &o.UserID, &o.Status, &o.Currency, &o.TotalAmount, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

func insertOutboxTx(ctx context.Context, tx store.Tx, eventType, site, entityType, entityID string, payload map[string]any) error {
	raw := "{}"
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("marshal outbox payload: %w", err)
		}
		raw = string(b)
	}
	return store.EmitTx(ctx, tx, eventType, site, entityType, entityID, raw)
}
