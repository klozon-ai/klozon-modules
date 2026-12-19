package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"crypto/sha256"
	commerce "github.com/klozon-ai/klozon-modules/services/commerce"
	"github.com/klozon-ai/klozon/service"
	"github.com/spf13/cobra"
)

func registerOrders(root *cobra.Command, opts *options) {
	for _, spec := range []struct{ name, perm, help string }{
		{"payments", "payment:read", "Read payment records for reconciliation"},
		{"list", "order:read", "List recent orders"},
		{"get", "order:read", "Inspect an order and its delivery details"},
		{"inventory", "order:write", "Inspect stock or set available units"},
		{"ship", "order:write", "Ship a paid order"},
		{"complete", "order:write", "Mark a shipment delivered"},
		{"cancel", "order:write", "Close an unpaid order and release stock"},
		{"refund", "payment:refund", "Request a full refund before shipment"},
		{"reconcile", "payment:reconcile", "Query WeChat and reconcile payment or refund"},
	} {
		var id, slug, carrier, tracking string
		var dry bool
		var confirm string
		var qty, limit, offset int
		read := spec.name == "payments" || spec.name == "list" || spec.name == "get"
		cmd := &cobra.Command{Use: spec.name, Short: spec.help, Args: cobra.NoArgs, Annotations: map[string]string{"permission": spec.perm}, RunE: func(c *cobra.Command, _ []string) error {
			db, site := opts.db, opts.site
			if opts.strict && opts.provider == "mock" {
				return fmt.Errorf("mock is not allowed in strict mode")
			}
			ctx, cancel := context.WithTimeout(c.Context(), 30*time.Second)
			defer cancel()
			ok, err := service.Capabilities(db).IsEnabled(ctx, site, "commerce")
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("FEATURE_DISABLED: commerce")
			}
			if (spec.name == "refund" || spec.name == "reconcile") && !dry && opts.provider == "disabled" {
				return fmt.Errorf("configure the original payment provider")
			}
			if spec.name == "inventory" && c.Flags().Changed("set") && qty < 0 {
				return commerce.ErrInvalidInput
			}
			if !read && (spec.name != "inventory" || qty >= 0) {
				digest := func(plan any) (string, error) {
					raw, err := json.Marshal([]any{site, opts.actor.TokenID, opts.provider, spec.name, plan})
					if err != nil {
						return "", err
					}
					return fmt.Sprintf("%x", sha256.Sum256(raw)), nil
				}
				review := func(plan any) error {
					expected, err := digest(plan)
					if err != nil {
						return err
					}
					if confirm != expected {
						return fmt.Errorf("review --dry-run then use --confirm <digest>")
					}
					if op, ok := plan.(commerce.Operation); ok && op.Provider != "" && (spec.name == "cancel" || spec.name == "refund" || spec.name == "reconcile") && op.Provider != opts.provider {
						return fmt.Errorf("configure the original payment provider")
					}
					return nil
				}
				var result any
				if spec.name == "inventory" {
					result, err = commerce.Inventory(ctx, db, site, slug, qty, dry, review)
				} else {
					result, err = commerce.Operate(ctx, db, site, id, spec.name, carrier, tracking, dry, review)
				}
				if err != nil {
					return err
				}
				if dry {
					hash, err := digest(result)
					if err != nil {
						return err
					}
					return success(map[string]any{"plan": result, "digest": hash})
				}
				return success(result)
			}
			var data any
			switch spec.name {
			case "inventory":
				data, err = commerce.Inventory(ctx, db, site, slug, -1, true, nil)
			case "payments":
				if id == "" {
					return fmt.Errorf("--id is required")
				}
				rows, e := db.QueryContext(ctx, "SELECT id,provider,provider_tx_id,status,currency,amount,created_at,updated_at FROM svc_shop_payments WHERE order_id=? AND site=? ORDER BY created_at DESC,id", id, site)
				if e != nil {
					return e
				}
				defer rows.Close()
				list := []commerce.Payment{}
				for rows.Next() {
					p := commerce.Payment{OrderID: id, Site: site}
					if e := rows.Scan(&p.ID, &p.Provider, &p.ProviderTxID, &p.Status, &p.Currency, &p.Amount, &p.CreatedAt, &p.UpdatedAt); e != nil {
						return e
					}
					list = append(list, p)
				}
				data, err = list, rows.Err()
			case "list":
				if limit < 1 || limit > 100 || offset < 0 {
					return fmt.Errorf("limit must be 1..100 and offset nonnegative")
				}
				rows, e := db.QueryContext(ctx, "SELECT id,order_no,status,total_amount,currency FROM svc_shop_orders WHERE site=? ORDER BY created_at DESC,id DESC LIMIT ? OFFSET ?", site, limit, offset)
				if e != nil {
					return e
				}
				defer rows.Close()
				list := []commerce.Order{}
				for rows.Next() {
					o := commerce.Order{Site: site}
					if e = rows.Scan(&o.ID, &o.OrderNo, &o.Status, &o.TotalAmount, &o.Currency); e != nil {
						return e
					}
					list = append(list, o)
				}
				data, err = list, rows.Err()
			case "get":
				var user, shipping, company, number string
				if e := db.QueryRowContext(ctx, "SELECT user_id,shipping,carrier,tracking FROM svc_shop_order_operations WHERE site=? AND order_id=?", site, id).Scan(&user, &shipping, &company, &number); e != nil {
					return e
				}
				order, e := commerce.GetOrder(ctx, db, site, user, id)
				if e != nil {
					return e
				}
				data = map[string]any{"order": order, "shipping": json.RawMessage(shipping), "carrier": company, "tracking": number}
			}
			if err != nil {
				return err
			}
			return success(data)
		}}
		f := cmd.Flags()
		if spec.name == "list" {
			f.IntVar(&limit, "limit", 20, "orders per page (1..100)")
			f.IntVar(&offset, "offset", 0, "orders to skip")
		}
		if spec.name == "inventory" {
			f.StringVar(&slug, "slug", "", "product slug")
			f.IntVar(&qty, "set", -1, "set available quantity")
		} else if spec.name != "list" {
			f.StringVar(&id, "id", "", "order ID")
		}
		if !read {
			f.BoolVar(&dry, "dry-run", false, "preview without contacting payment provider")
			f.StringVar(&confirm, "confirm", "", "reviewed digest")
			cmd.MarkFlagsMutuallyExclusive("dry-run", "confirm")
		}
		if spec.name == "ship" {
			f.StringVar(&carrier, "carrier", "", "shipping carrier")
			f.StringVar(&tracking, "tracking", "", "tracking number")
		}
		root.AddCommand(cmd)
	}
}
