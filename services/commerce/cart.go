package commerce

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	store "github.com/klozon-ai/klozon/service"
)

// CartItem represents a line item inside a member's shopping cart.
type CartItem struct {
	ID          string `json:"id"`
	ProductSlug string `json:"productSlug"`
	Quantity    int    `json:"quantity"`
}

// Cart represents a member's shopping cart for a specific site.
type Cart struct {
	ID     string     `json:"id"`
	Site   string     `json:"site"`
	UserID string     `json:"userId"`
	Items  []CartItem `json:"items"`
}

// GetOrCreateCart returns the user's cart for site, creating one if absent.
func GetOrCreateCart(ctx context.Context, db store.DB, site, userID string) (*Cart, error) {
	site = normalizeSite(site)
	cartID, err := ensureCartID(ctx, db, site, userID)
	if err != nil {
		return nil, err
	}
	return loadCartByID(ctx, db, cartID, site, userID)
}

// AddCartItem validates the published product and adds or increments quantity in the user's cart.
func AddCartItem(ctx context.Context, db store.DB, site, userID, productSlug string, quantity int) (*Cart, error) {
	site = normalizeSite(site)
	productSlug = strings.TrimSpace(productSlug)
	if productSlug == "" || quantity <= 0 {
		return nil, fmt.Errorf("%w: productSlug and positive quantity are required", ErrInvalidInput)
	}

	// Ensure the product exists and is published.
	var prodID string
	err := db.QueryRowContext(ctx,
		`SELECT id FROM contents WHERE site = ? AND type = 'product' AND slug = ? AND status = 'published' AND deleted_at IS NULL`,
		site, productSlug,
	).Scan(&prodID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: published product %q not found", ErrNotFound, productSlug)
	}
	if err != nil {
		return nil, fmt.Errorf("check product: %w", err)
	}

	cartID, err := ensureCartID(ctx, db, site, userID)
	if err != nil {
		return nil, err
	}

	now := db.Dialect().FormatTime(time.Now())
	var itemID string
	var existingQty int
	err = db.QueryRowContext(ctx,
		`SELECT id, quantity FROM svc_shop_cart_items WHERE cart_id = ? AND product_slug = ?`,
		cartID, productSlug,
	).Scan(&itemID, &existingQty)
	if errors.Is(err, sql.ErrNoRows) {
		_, err = db.ExecContext(ctx,
			`INSERT INTO svc_shop_cart_items (id, cart_id, product_slug, quantity, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			uuid.NewString(), cartID, productSlug, quantity, now, now,
		)
	} else if err == nil {
		_, err = db.ExecContext(ctx,
			`UPDATE svc_shop_cart_items SET quantity = ?, updated_at = ? WHERE id = ?`,
			existingQty+quantity, now, itemID,
		)
	}
	if err != nil {
		return nil, fmt.Errorf("upsert cart item: %w", err)
	}

	return loadCartByID(ctx, db, cartID, site, userID)
}

// RemoveCartItem removes a product from the user's cart.
func RemoveCartItem(ctx context.Context, db store.DB, site, userID, productSlug string) (*Cart, error) {
	site = normalizeSite(site)
	cartID, err := ensureCartID(ctx, db, site, userID)
	if err != nil {
		return nil, err
	}
	if _, err := db.ExecContext(ctx,
		`DELETE FROM svc_shop_cart_items WHERE cart_id = ? AND product_slug = ?`,
		cartID, strings.TrimSpace(productSlug),
	); err != nil {
		return nil, fmt.Errorf("delete cart item: %w", err)
	}
	return loadCartByID(ctx, db, cartID, site, userID)
}

func ensureCartID(ctx context.Context, db store.DB, site, userID string) (string, error) {
	var cartID string
	err := db.QueryRowContext(ctx, `SELECT id FROM svc_shop_carts WHERE site = ? AND user_id = ?`, site, userID).Scan(&cartID)
	if err == nil {
		return cartID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("query cart: %w", err)
	}

	cartID = uuid.NewString()
	now := db.Dialect().FormatTime(time.Now())
	_, err = db.ExecContext(ctx,
		`INSERT INTO svc_shop_carts (id, site, user_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		cartID, site, userID, now, now,
	)
	if err != nil {
		return "", fmt.Errorf("create cart: %w", err)
	}
	return cartID, nil
}

func loadCartByID(ctx context.Context, db store.DB, cartID, site, userID string) (*Cart, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT id, product_slug, quantity FROM svc_shop_cart_items WHERE cart_id = ? ORDER BY created_at ASC`,
		cartID,
	)
	if err != nil {
		return nil, fmt.Errorf("list cart items: %w", err)
	}
	defer rows.Close()

	items := make([]CartItem, 0)
	for rows.Next() {
		var it CartItem
		if err := rows.Scan(&it.ID, &it.ProductSlug, &it.Quantity); err != nil {
			return nil, fmt.Errorf("scan cart item: %w", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &Cart{
		ID:     cartID,
		Site:   site,
		UserID: userID,
		Items:  items,
	}, nil
}
