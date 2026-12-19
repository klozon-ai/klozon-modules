package commerce

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/klozon-ai/klozon/service"
	"net/http"
	"net/http/httptest"

	"strings"
	"testing"

	store "github.com/klozon-ai/klozon/service/servicetest"
)

func signTestWebhook(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func seedSiteCapabilities(t *testing.T, db service.DB, site string, caps map[string]bool) {
	t.Helper()
	rec := &store.ContentRecord{Site: site, Type: "site_config", Slug: "site-config", Title: site, Status: "published", Payload: map[string]any{"capabilities": caps}}
	if err := store.SeedContent(context.Background(), db, rec); err != nil {
		t.Fatal(err)
	}
}

func TestCommerceAuth_CapabilityEnabledAndDisabled(t *testing.T) {
	db, err := testDB(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	seedSiteCapabilities(t, db, "site-disabled", map[string]bool{"auth": false, "commerce": false})
	seedSiteCapabilities(t, db, "site-enabled", map[string]bool{"auth": true, "commerce": false})

	srv := NewHandler(db, nil, nil)
	handler := srv.routes("")

	// 1. Disabled site -> 403 FEATURE_DISABLED
	regBody := `{"email":"alice@example.com","password":"secret123","name":"Alice"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register?site=site-disabled", bytes.NewBufferString(regBody))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when auth disabled, got %d: %s", rec.Code, rec.Body.String())
	}
	var errEnv struct {
		OK    bool `json:"ok"`
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &errEnv)
	if errEnv.Error.Code != "FEATURE_DISABLED" {
		t.Fatalf("expected FEATURE_DISABLED, got %q", errEnv.Error.Code)
	}

	// 2. Enabled site -> register -> 201 + Cache-Control: no-store
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/register?site=site-enabled", bytes.NewBufferString(regBody))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on register, got %d: %s", rec.Code, rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("expected Cache-Control: no-store, got %q", cc)
	}

	// 3. Login -> 200 + token
	loginBody := `{"email":"alice@example.com","password":"secret123"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login?site=site-enabled", bytes.NewBufferString(loginBody))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d: %s", rec.Code, rec.Body.String())
	}
	var loginEnv struct {
		OK   bool `json:"ok"`
		Data struct {
			Token string `json:"token"`
			User  struct {
				Email string `json:"email"`
			} `json:"user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &loginEnv); err != nil {
		t.Fatal(err)
	}
	if loginEnv.Data.Token == "" || loginEnv.Data.User.Email != "alice@example.com" {
		t.Fatalf("unexpected login response: %+v", loginEnv)
	}

	// 4. GET /api/v1/auth/me -> 200 + no-store
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me?site=site-enabled", nil)
	req.Header.Set("Authorization", "Bearer "+loginEnv.Data.Token)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /auth/me, got %d: %s", rec.Code, rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("expected Cache-Control: no-store on /auth/me, got %q", cc)
	}

	// 5. Suspended user loses access immediately even with an unexpired token.
	if _, err := db.ExecContext(context.Background(), `UPDATE svc_shop_users SET status = 'suspended' WHERE email = 'alice@example.com'`); err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me?site=site-enabled", nil)
	req.Header.Set("Authorization", "Bearer "+loginEnv.Data.Token)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for suspended user, got %d: %s", rec.Code, rec.Body.String())
	}

	// 6. Password shorter than 8 characters is rejected.
	shortReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register?site=site-enabled", bytes.NewBufferString(`{"email":"short@example.com","password":"short","name":"Short"}`))
	shortRec := httptest.NewRecorder()
	handler.ServeHTTP(shortRec, shortReq)
	if shortRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for short password, got %d: %s", shortRec.Code, shortRec.Body.String())
	}
}

func TestCommerceFlow_CartOrderAndIdempotentPayment(t *testing.T) {
	t.Setenv("SHOP_PAYMENT_PROVIDER", "mock")
	const webhookSecret = "test-payment-webhook-secret"
	t.Setenv("SHOP_PAYMENT_WEBHOOK_SECRET", webhookSecret)

	db, err := testDB(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	seedSiteCapabilities(t, db, "store-off", map[string]bool{"auth": true, "commerce": false})
	seedSiteCapabilities(t, db, "store-on", map[string]bool{"auth": true, "commerce": true})

	// Seed a published product in store-on.
	data := map[string]any{
		"slug":     "widget-pro",
		"title":    "Widget Pro",
		"price":    199.5,
		"currency": "CNY",
		"status":   "published",
	}
	prodRec := &store.ContentRecord{Site: "store-on", Type: "product", Slug: data["slug"].(string), Title: data["title"].(string), Status: "published", Payload: data}
	if err := store.SeedContent(context.Background(), db, prodRec); err != nil {
		t.Fatal(err)
	}

	srv := NewHandler(db, nil, nil)
	handler := srv.routes("")

	// 1. Commerce disabled -> POST /api/v1/orders returns 403 FEATURE_DISABLED
	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders?site=store-off", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 FEATURE_DISABLED, got %d: %s", rec.Code, rec.Body.String())
	}

	// 2. Register user on store-on
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/register?site=store-on", bytes.NewBufferString(`{"email":"buyer@example.com","password":"password123","name":"Buyer"}`))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register failed: %d %s", rec.Code, rec.Body.String())
	}
	var authEnv struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &authEnv)
	token := authEnv.Data.Token

	// 3. Add item to cart
	req = httptest.NewRequest(http.MethodPost, "/api/v1/carts/items?site=store-on", bytes.NewBufferString(`{"productSlug":"widget-pro","quantity":2}`))
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("add cart item failed: %d %s", rec.Code, rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("expected no-store on cart response, got %q", cc)
	}

	// 4. Create order from cart -> clears cart and snapshots price
	req = httptest.NewRequest(http.MethodPost, "/api/v1/orders?site=store-on", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create order failed: %d %s", rec.Code, rec.Body.String())
	}
	var orderEnv struct {
		Data struct {
			ID          string  `json:"id"`
			OrderNo     string  `json:"orderNo"`
			Status      string  `json:"status"`
			TotalAmount float64 `json:"totalAmount"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &orderEnv)
	if orderEnv.Data.TotalAmount != 399.0 || orderEnv.Data.Status != "pending" {
		t.Fatalf("unexpected order: %+v", orderEnv.Data)
	}

	// Verify cart is now empty.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/carts?site=store-on", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var cartEnv struct {
		Data struct {
			Items []any `json:"items"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &cartEnv)
	if len(cartEnv.Data.Items) != 0 {
		t.Fatalf("expected empty cart after order creation, got %d items", len(cartEnv.Data.Items))
	}

	// 5. Create payment
	payBody, _ := json.Marshal(map[string]string{"orderId": orderEnv.Data.ID})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/payments?site=store-on", bytes.NewReader(payBody))
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create payment failed: %d %s", rec.Code, rec.Body.String())
	}
	var payEnv struct {
		Data struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &payEnv)

	// 6. Unsigned and tampered webhooks must be rejected with 401 INVALID_SIGNATURE.
	whBody, _ := json.Marshal(map[string]string{
		"paymentId":    payEnv.Data.ID,
		"status":       "paid",
		"providerTxId": "mock_tx_final",
	})
	unsignedReq := httptest.NewRequest(http.MethodPost, "/api/v1/payments/webhook?site=store-on", bytes.NewReader(whBody))
	unsignedRec := httptest.NewRecorder()
	handler.ServeHTTP(unsignedRec, unsignedReq)
	if unsignedRec.Code != http.StatusUnauthorized || !strings.Contains(unsignedRec.Body.String(), "INVALID_SIGNATURE") {
		t.Fatalf("expected 401 INVALID_SIGNATURE for unsigned webhook, got %d %s", unsignedRec.Code, unsignedRec.Body.String())
	}
	badSigReq := httptest.NewRequest(http.MethodPost, "/api/v1/payments/webhook?site=store-on", bytes.NewReader(whBody))
	badSigReq.Header.Set("X-Klz-Signature", "sha256=deadbeef")
	badSigRec := httptest.NewRecorder()
	handler.ServeHTTP(badSigRec, badSigReq)
	if badSigRec.Code != http.StatusUnauthorized || !strings.Contains(badSigRec.Body.String(), "INVALID_SIGNATURE") {
		t.Fatalf("expected 401 INVALID_SIGNATURE for bad signature, got %d %s", badSigRec.Code, badSigRec.Body.String())
	}

	// 7. Send signed payment webhook twice -> first transitions order to paid, second is idempotent
	sig := signTestWebhook(whBody, webhookSecret)
	for attempt := 1; attempt <= 2; attempt++ {
		req = httptest.NewRequest(http.MethodPost, "/api/v1/payments/webhook?site=store-on", bytes.NewReader(whBody))
		req.Header.Set("X-Klz-Signature", sig)
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("webhook attempt %d failed: %d %s", attempt, rec.Code, rec.Body.String())
		}
		var whEnv struct {
			Data struct {
				Idempotent bool `json:"idempotent"`
				Payment    struct {
					Status string `json:"status"`
				} `json:"payment"`
			} `json:"data"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &whEnv)
		if whEnv.Data.Payment.Status != "paid" {
			t.Fatalf("expected paid status on attempt %d, got %q", attempt, whEnv.Data.Payment.Status)
		}
		if attempt == 1 && whEnv.Data.Idempotent {
			t.Fatalf("first webhook should not be idempotent")
		}
		if attempt == 2 && !whEnv.Data.Idempotent {
			t.Fatalf("second webhook must be idempotent")
		}
	}

	// Verify order is paid and outbox has exactly 1 payment.paid event.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/orders/"+orderEnv.Data.ID+"?site=store-on", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	_ = json.Unmarshal(rec.Body.Bytes(), &orderEnv)
	if orderEnv.Data.Status != "paid" {
		t.Fatalf("expected order status paid, got %q", orderEnv.Data.Status)
	}

	var outboxCount int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM events_outbox WHERE site = 'store-on' AND event_type = 'payment.paid'`).Scan(&outboxCount); err != nil {
		t.Fatal(err)
	}
	if outboxCount != 1 {
		t.Fatalf("expected 1 payment.paid outbox event, got %d", outboxCount)
	}
}

func TestCommercePaymentWebhook_FailsClosedWithoutSecret(t *testing.T) {
	t.Setenv("SHOP_PAYMENT_WEBHOOK_SECRET", "")

	db, err := testDB(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	seedSiteCapabilities(t, db, "store-on", map[string]bool{"auth": true, "commerce": true})
	srv := NewHandler(db, nil, nil)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/webhook?site=store-on", bytes.NewBufferString(`{"paymentId":"p1","status":"paid"}`))
	rec := httptest.NewRecorder()
	srv.routes("").ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "WEBHOOK_DISABLED") {
		t.Fatalf("expected 503 WEBHOOK_DISABLED without secret, got %d %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("expected global nosniff header, got %q", got)
	}

	// Oversized JSON body on register must be rejected with 400 INVALID_BODY.
	bigBody := `{"email":"a@b.com","password":"password123","name":"` + strings.Repeat("x", 70<<10) + `"}`
	bigReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register?site=store-on", strings.NewReader(bigBody))
	bigRec := httptest.NewRecorder()
	srv.routes("").ServeHTTP(bigRec, bigReq)
	if bigRec.Code != http.StatusBadRequest || !strings.Contains(bigRec.Body.String(), "INVALID_BODY") {
		t.Fatalf("expected 400 INVALID_BODY for oversized body, got %d %s", bigRec.Code, bigRec.Body.String())
	}
}

func testDB(ctx context.Context) (service.DB, error) {
	db, err := store.TestDatabase(ctx)
	if err != nil {
		return nil, err
	}
	if _, err = Migrate(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func TestLegacyDatabaseRefusedAndSiteRequired(t *testing.T) {
	ctx := t.Context()
	db, err := store.TestDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES ('0004_commerce')"); err != nil {
		t.Fatal(err)
	}
	if _, err = Migrate(ctx, db); err == nil {
		t.Fatal("overlaid a legacy database")
	}
	rr := httptest.NewRecorder()
	NewHandler(db, nil, nil).Routes("").ServeHTTP(rr, httptest.NewRequest("GET", "/api/v1/orders", nil))
	if rr.Code != 404 {
		t.Fatal("unbound shop served traffic")
	}
}
