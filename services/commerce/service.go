package commerce

import (
	"context"
	"embed"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/klozon-ai/klozon/service"
)

//go:embed migrations
var migrations embed.FS

func Migrate(ctx context.Context, db service.DB) ([]string, error) {
	// Never overlay a populated legacy installation with an apparently empty store.
	var legacy int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version=?", "0004_commerce").Scan(&legacy); err != nil {
		return nil, err
	}
	if legacy != 0 {
		return nil, fmt.Errorf("legacy database detected; provision a fresh target and reconcile data before cutover")
	}
	return service.Migrate(ctx, db, migrations)
}

type response struct {
	http.ResponseWriter
	code int
}

func (w *response) WriteHeader(status int) { w.code = status; w.ResponseWriter.WriteHeader(status) }

// Routes binds one storefront. Production callers must supply the workspace site.
func (h *Handler) Routes(site string) http.Handler {
	if site == "" {
		return http.NotFoundHandler()
	}
	return h.routes(site)
}

func (h *Handler) routes(site string) http.Handler {
	mux := http.NewServeMux()
	caps := service.Capabilities(h.db)
	for _, r := range []struct {
		pattern, capability string
		fn                  http.HandlerFunc
	}{
		{"POST /api/v1/auth/register", "auth", h.HandleRegister},
		{"POST /api/v1/auth/login", "auth", h.HandleLogin},
		{"GET /api/v1/auth/me", "auth", h.HandleMe},
		{"GET /api/v1/carts", "commerce", h.HandleGetCart},
		{"POST /api/v1/carts/items", "commerce", h.HandleAddCartItem},
		{"DELETE /api/v1/carts/items/{slug}", "commerce", h.HandleRemoveCartItem},
		{"POST /api/v1/orders", "commerce", h.HandleCreateOrder},
		{"GET /api/v1/orders", "commerce", h.HandleListOrders},
		{"GET /api/v1/orders/{id}", "commerce", h.HandleGetOrder},
		{"GET /api/v1/payments/status", "commerce", func(w http.ResponseWriter, r *http.Request) {
			writeJSONSuccess(w, 200, map[string]any{"provider": h.ProviderName(requestSite(r))})
		}},
		{"POST /api/v1/payments", "commerce", h.HandleCreatePayment},
		{"POST /api/v1/payments/webhook", "commerce", h.HandlePaymentWebhook},
	} {
		mux.Handle(r.pattern, caps.Require(r.capability, r.fn))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if site != "" {
			q := r.URL.Query()
			if v := q.Get("site"); v != "" && v != site {
				writeJSONError(w, 403, "SITE_MISMATCH", "unexpected site")
				return
			}
			q.Set("site", site)
			r.URL.RawQuery = q.Encode()
		}
		if r.Method == "GET" || r.Method == "HEAD" {
			mux.ServeHTTP(w, r)
			return
		}
		_, pattern := mux.Handler(r)
		entry := service.AuditEntry{Site: requestSite(r), Command: "shop:http:" + pattern, Status: "started"}
		if err := service.Audit(r.Context(), h.db, entry); err != nil {
			writeJSONError(w, 503, "AUDIT_FAILED", "cannot start audited request")
			return
		}
		rec := &response{w, 200}
		mux.ServeHTTP(rec, r)
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 3*time.Second)
		defer cancel()
		entry.Status = "succeeded"
		if rec.code >= 400 {
			entry.Status = "failed"
		}
		entry.Reason = fmt.Sprintf("HTTP %d", rec.code)
		if err := service.Audit(ctx, h.db, entry); err != nil {
			log.Print("shop HTTP outcome audit failed")
		}
	})
}

// Ready checks the separately managed schema before accepting traffic.
func Ready(ctx context.Context, db service.DB) error {
	for _, name := range []string{"users", "carts", "cart_items", "orders", "order_items", "payments", "inventory", "order_operations", "stock_reservations", "payment_sessions"} {
		rows, err := db.QueryContext(ctx, "SELECT 1 FROM svc_shop_"+name+" WHERE 1=0")
		if err != nil {
			return fmt.Errorf("storefront schema unavailable; run klz-shop migrate")
		}
		rows.Close()
	}
	return nil
}

//go:embed storefront.json
var descriptor []byte

func Contract() (service.Contract, error) { return service.ParseContract(descriptor) }
