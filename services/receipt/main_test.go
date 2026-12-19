package main

import (
	"github.com/klozon-ai/klozon/service"
	"github.com/klozon-ai/klozon/service/servicetest"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPrivateReceipt(t *testing.T) {
	db, err := servicetest.TestDatabase(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for range 2 {
		if _, err = service.Migrate(t.Context(), db, files); err != nil {
			t.Fatal(err)
		}
	}
	secret := strings.Repeat("x", 32)
	h := handler(db, "test", secret)
	for _, c := range []struct {
		token, body string
		status      int
	}{{"wrong", "{}", 401}, {secret, "{}", 200}, {secret, "{}", 200}, {secret, `{"changed":true}`, 409}} {
		req := httptest.NewRequest("POST", "/receive", strings.NewReader(c.body))
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Idempotency-Key", "key")
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		if rr.Code != c.status {
			t.Fatal(rr.Code)
		}
	}
	var count int
	if err = db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM events_outbox WHERE event_type='receipt.recorded'").Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
}
