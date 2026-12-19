package commerce

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	store "github.com/klozon-ai/klozon/service"
)

type Review func(plan any) error

type Operation struct {
	Provider      string  `json:"provider,omitempty"`
	OrderID       string  `json:"orderId"`
	OrderNo       string  `json:"orderNo"`
	Site          string  `json:"site"`
	From          string  `json:"from"`
	To            string  `json:"to"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
	Carrier       string  `json:"carrier,omitempty"`
	Tracking      string  `json:"tracking,omitempty"`
	RefundID      string  `json:"refundId,omitempty"`
	GatewayStatus string  `json:"gatewayStatus,omitempty"`
	DryRun        bool    `json:"dryRun"`
}

func Operate(ctx context.Context, db store.DB, site, id, action, carrier, tracking string, dry bool, review Review) (Operation, error) {
	return operate(ctx, db, site, id, action, carrier, tracking, dry, NewWeChat, review)
}

func operate(ctx context.Context, db store.DB, site, id, action, carrier, tracking string, dry bool, connect func(context.Context) (*WeChat, error), review Review) (Operation, error) {
	o := Operation{OrderID: id, Site: site, DryRun: dry, Carrier: carrier, Tracking: tracking}
	if id == "" {
		return o, fmt.Errorf("--id is required")
	}
	var provider string
	err := db.QueryRowContext(ctx, `SELECT o.order_no,o.status,o.total_amount,o.currency,x.refund_id,COALESCE(p.provider,'')
 FROM svc_shop_orders o JOIN svc_shop_order_operations x ON o.id=x.order_id LEFT JOIN svc_shop_payments p ON o.id=p.order_id AND p.status IN ('pending','paid','refunded')
 WHERE o.site=? AND o.id=? ORDER BY p.created_at DESC LIMIT 1`, site, id).Scan(&o.OrderNo, &o.From, &o.Amount, &o.Currency, &o.RefundID, &provider)
	if err != nil {
		return o, err
	}
	switch action {
	case "ship":
		if o.From != "paid" || strings.TrimSpace(carrier) == "" || strings.TrimSpace(tracking) == "" || len(carrier) > 128 || len(tracking) > 128 {
			return o, fmt.Errorf("shipping requires a paid order, --carrier and --tracking")
		}
		o.To = "shipped"
	case "complete":
		if o.From != "shipped" {
			return o, ErrInvalidState
		}
		o.To = "completed"
	case "cancel":
		if o.From != "pending" && o.From != "closing" {
			return o, ErrInvalidState
		}
		o.To = "cancelled"
	case "refund":
		if o.From != "paid" && o.From != "refunding" {
			return o, ErrInvalidState
		}
		o.RefundID = "R" + o.OrderNo
		o.To = "refunding"
	case "reconcile":
		if provider != "wechat" {
			return o, ErrInvalidState
		}
		o.To = o.From
	default:
		return o, ErrInvalidInput
	}
	o.Provider = provider
	if dry {
		return o, nil
	}
	if review != nil {
		plan := o
		plan.DryRun = true
		if err := review(plan); err != nil {
			return o, err
		}
	}
	if provider == "wechat" && (action == "cancel" || action == "refund" || action == "reconcile") {
		wx, err := connect(ctx)
		if err != nil {
			return o, err
		}
		if wx.site != site {
			return o, ErrInvalidState
		}
		if action == "refund" || action == "reconcile" && o.From == "refunding" {
			if o.From == "paid" {
				if err = o.apply(ctx, db); err != nil {
					return o, err
				}
				o.From = "refunding"
			}
			amount, err := cents(o.Amount)
			if err != nil {
				return o, err
			}
			o.GatewayStatus, err = wx.refund(ctx, o.OrderNo, o.RefundID, amount, action == "reconcile")
			if err != nil {
				return o, err
			}
			if o.GatewayStatus != "SUCCESS" {
				return o, nil
			}
			o.To = "refunded"
		} else {
			if action == "cancel" && o.From == "pending" {
				o.To = "closing"
				if err = o.apply(ctx, db); err != nil {
					return o, err
				}
				o.From = "closing"
			}
			o.GatewayStatus, err = wx.trade(ctx, db, o.OrderNo, action == "cancel")
			if err != nil {
				return o, err
			}
			if o.GatewayStatus == "paid" {
				if o.From == "pending" || o.From == "closing" {
					o.To = "paid"
				}
				return o, nil
			}
			if o.GatewayStatus != "closed" || (o.From != "pending" && o.From != "closing") {
				return o, nil
			}
			o.To = "cancelled"
		}
	} else if action == "refund" {
		if provider != "mock" {
			return o, ErrInvalidState
		}
		o.To = "refunded"
	}
	return o, o.apply(ctx, db)
}

func (o Operation) apply(ctx context.Context, db store.DB) error {
	tx, err := db.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	q := "UPDATE svc_shop_orders SET status=?,updated_at=? WHERE id=? AND site=? AND status=?"
	guardSession := o.To == "cancelled" && o.From == "pending"
	if guardSession {
		q += " AND NOT EXISTS (SELECT 1 FROM svc_shop_payment_sessions WHERE order_id=?)"
	}
	args := []any{o.To, db.Dialect().FormatTime(time.Now()), o.OrderID, o.Site, o.From}
	if guardSession {
		args = append(args, o.OrderID)
	}
	res, err := tx.ExecContext(ctx, q, args...)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return ErrInvalidState
	}
	switch o.To {
	case "shipped":
		_, err = tx.ExecContext(ctx, "UPDATE svc_shop_order_operations SET carrier=?,tracking=? WHERE order_id=?", o.Carrier, o.Tracking, o.OrderID)
	case "refunding":
		_, err = tx.ExecContext(ctx, "UPDATE svc_shop_order_operations SET refund_id=? WHERE order_id=?", o.RefundID, o.OrderID)
	case "refunded":
		var changed sql.Result
		changed, err = tx.ExecContext(ctx, "UPDATE svc_shop_payments SET status='refunded' WHERE order_id=? AND status='paid'", o.OrderID)
		if err == nil {
			if n, e := changed.RowsAffected(); e != nil || n != 1 {
				return ErrInvalidState
			}
		}
	case "cancelled":
		_, err = tx.ExecContext(ctx, "UPDATE svc_shop_payments SET status='failed' WHERE order_id=? AND status='pending'", o.OrderID)
	}
	if err != nil {
		return err
	}
	if o.To == "cancelled" || o.To == "refunded" {
		rows, err := tx.QueryContext(ctx, "SELECT product_slug,quantity FROM svc_shop_stock_reservations WHERE order_id=? ORDER BY product_slug", o.OrderID)
		if err != nil {
			return err
		}
		var items []CheckoutItem
		for rows.Next() {
			var i CheckoutItem
			if err = rows.Scan(&i.ProductSlug, &i.Quantity); err != nil {
				rows.Close()
				return err
			}
			items = append(items, i)
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return err
		}
		for _, i := range items {
			res, err := tx.ExecContext(ctx, "UPDATE svc_shop_inventory SET available=available+? WHERE site=? AND product_slug=?", i.Quantity, o.Site, i.ProductSlug)
			if err != nil {
				return err
			}
			if n, e := res.RowsAffected(); e != nil || n != 1 {
				return ErrInvalidState
			}
		}
	}
	if err := insertOutboxTx(ctx, tx, "order."+o.To, o.Site, "order", o.OrderID, map[string]any{"orderNo": o.OrderNo, "from": o.From, "tracking": o.Tracking, "refundId": o.RefundID}); err != nil {
		return err
	}
	return tx.Commit()
}

func Inventory(ctx context.Context, db store.DB, site, slug string, quantity int, dry bool, review Review) (map[string]any, error) {
	if slug == "" || quantity < -1 || quantity > 2147483647 {
		return nil, ErrInvalidInput
	}
	var before int
	err := db.QueryRowContext(ctx, "SELECT available FROM svc_shop_inventory WHERE site=? AND product_slug=?", site, slug).Scan(&before)
	missing := errors.Is(err, sql.ErrNoRows)
	if err != nil && !missing {
		return nil, err
	}
	result := map[string]any{"site": site, "slug": slug, "tracked": !missing, "available": before, "dryRun": dry}
	if quantity < 0 {
		return result, nil
	}
	result["next"] = quantity
	if !dry && review != nil {
		result["dryRun"] = true
		if err := review(result); err != nil {
			return nil, err
		}
		result["dryRun"] = false
	}
	if dry || (!missing && quantity == before) {
		return result, nil
	}
	tx, err := db.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if missing {
		_, err = tx.ExecContext(ctx, "INSERT INTO svc_shop_inventory(site,product_slug,available) VALUES(?,?,?)", site, slug, quantity)
	} else {
		var res sql.Result
		res, err = tx.ExecContext(ctx, "UPDATE svc_shop_inventory SET available=? WHERE site=? AND product_slug=? AND available=?", quantity, site, slug, before)
		if err == nil {
			if n, e := res.RowsAffected(); e != nil || n != 1 {
				return nil, ErrInvalidState
			}
		}
	}
	if err != nil {
		return nil, err
	}
	if err = insertOutboxTx(ctx, tx, "inventory.changed", site, "product", slug, result); err != nil {
		return nil, err
	}
	return result, tx.Commit()
}
