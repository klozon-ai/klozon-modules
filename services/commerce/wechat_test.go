package commerce

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	store "github.com/klozon-ai/klozon/service/servicetest"
	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/core/auth/verifiers"
	"github.com/wechatpay-apiv3/wechatpay-go/core/notify"
	"github.com/wechatpay-apiv3/wechatpay-go/core/option"
	"github.com/wechatpay-apiv3/wechatpay-go/utils"
)

type gatewayTransport func(*http.Request) (*http.Response, error)

func (f gatewayTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestNativeCheckout(t *testing.T) {
	ctx := t.Context()
	db, err := testDB(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	user, err := RegisterUser(ctx, db, "shop", "a@example.org", "member-password", "Member")
	if err != nil {
		t.Fatal(err)
	}
	if err = store.SeedContent(ctx, db, &store.ContentRecord{Site: "shop", Slug: "widget", Type: "product", Title: "Widget", Status: "published", Payload: map[string]any{"price": 12.35}}); err != nil {
		t.Fatal(err)
	}
	if _, err = Inventory(ctx, db, "shop", "widget", 3, false, nil); err != nil {
		t.Fatal(err)
	}
	req := Checkout{Items: []CheckoutItem{{ProductSlug: "widget", Quantity: 2}}, RequestKey: "one", CustomerName: "Test", Phone: "123", ShippingAddress: "Test"}
	order, err := CreateOrder(ctx, db, "shop", user.ID, req, true)
	if err != nil {
		t.Fatal(err)
	}
	retry, err := CreateOrder(ctx, db, "shop", user.ID, req, true)
	if err != nil || retry.ID != order.ID {
		t.Fatal("duplicate checkout")
	}
	req.RequestKey = "second"
	if _, err = CreateOrder(ctx, db, "shop", user.ID, req, true); err == nil {
		t.Fatal("oversold")
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	const serial = "PUB_KEY_ID_TEST"
	sign := func(body string) http.Header {
		ts := fmt.Sprint(time.Now().Unix())
		sig, err := utils.SignSHA256WithRSA(ts+"\nnonce\n"+body+"\n", key)
		if err != nil {
			t.Fatal(err)
		}
		header := http.Header{}
		for k, v := range map[string]string{"Serial": serial, "Timestamp": ts, "Nonce": "nonce", "Signature": sig} {
			header.Set("Wechatpay-"+k, v)
		}
		header.Set("Content-Type", "application/json")
		return header
	}
	var paymentID string
	var prepay, refund int
	success := func(value int) string {
		return fmt.Sprintf(`{"mchid":"merchant","appid":"app","out_trade_no":%q,"transaction_id":"tx1","trade_state":"SUCCESS","attach":%q,"amount":{"total":%d,"currency":"CNY"}}`, order.OrderNo, paymentID, value)
	}
	transport := gatewayTransport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") == "" {
			t.Fatal("missing merchant signature")
		}
		var response string
		switch {
		case strings.HasSuffix(r.URL.Path, "/native"):
			prepay++
			var body struct {
				Attach string
				Amount struct{ Total int }
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Amount.Total != 2470 {
				t.Fatal("wrong minor units")
			}
			paymentID = body.Attach
			response = `{"code_url":"weixin://wxpay/bizpayurl?pr=test"}`
		case strings.Contains(r.URL.Path, "/refund/"):
			status := "SUCCESS"
			if r.Method == "POST" {
				refund++
				status = "PROCESSING"
			}
			response = fmt.Sprintf(`{"out_trade_no":%q,"out_refund_no":%q,"status":%q,"amount":{"total":2470,"refund":2470,"currency":"CNY"}}`, order.OrderNo, "R"+order.OrderNo, status)
		default:
			response = success(2470)
		}
		return &http.Response{Request: r, StatusCode: 200, Header: sign(response), Body: io.NopCloser(strings.NewReader(response))}, nil
	})
	client, err := core.NewClient(ctx, option.WithWechatPayPublicKeyAuthCipher("merchant", "test", key, serial, &key.PublicKey), option.WithHTTPClient(&http.Client{Transport: transport}))
	if err != nil {
		t.Fatal(err)
	}
	wx := &WeChat{app: "app", merchant: "merchant", site: "shop", callback: "https://example.org/notify"}
	wx.pay.Client = client
	wx.refunds.Client = client
	secret := make([]byte, 32)
	if _, err = rand.Read(secret); err != nil {
		t.Fatal(err)
	}
	wx.notifications, err = notify.NewRSANotifyHandler(string(secret), verifiers.NewSHA256WithRSAPubkeyVerifier(serial, key.PublicKey))
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		payment, err := CreatePayment(ctx, db, wx, "shop", user.ID, order.ID)
		if err != nil || payment.CodeURL == "" || prepay != 1 {
			t.Fatalf("prepay %v calls=%d", err, prepay)
		}
	}
	block, _ := aes.NewCipher(secret)
	gcm, _ := cipher.NewGCM(block)
	callback := func(amount int, signed bool) int {
		nonce := make([]byte, gcm.NonceSize())
		_, _ = rand.Read(nonce)
		n := base64.StdEncoding.EncodeToString(nonce)[:12]
		sealed := gcm.Seal(nil, []byte(n), []byte(success(amount)), []byte("transaction"))
		body, _ := json.Marshal(map[string]any{"event_type": "TRANSACTION.SUCCESS", "resource": map[string]any{"algorithm": "AEAD_AES_256_GCM", "associated_data": "transaction", "nonce": n, "ciphertext": base64.StdEncoding.EncodeToString(sealed)}})
		r := httptest.NewRequest("POST", "/api/v1/payments/webhook", bytes.NewReader(body))
		if signed {
			r.Header = sign(string(body))
		}
		w := httptest.NewRecorder()
		NewHandler(db, nil, wx).HandlePaymentWebhook(w, r)
		return w.Code
	}
	if callback(2470, false) != 400 || callback(999, true) != 400 {
		t.Fatal("accepted invalid callback")
	}
	for range 2 {
		if code := callback(2470, true); code != 204 {
			t.Fatalf("signed notification HTTP %d", code)
		}
	}
	var count int
	if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM events_outbox WHERE event_type='payment.paid'").Scan(&count); err != nil || count != 1 {
		t.Fatal("wrong event count")
	}
	connect := func(context.Context) (*WeChat, error) { return wx, nil }
	op := func(action string, dry bool) Operation {
		o, err := operate(ctx, db, "shop", order.ID, action, "", "", dry, connect, nil)
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	op("refund", true)
	if refund != 0 {
		t.Fatal("dry-run contacted gateway")
	}
	if op("refund", false).To != "refunding" || op("reconcile", false).To != "refunded" || refund != 1 {
		t.Fatal("bad refund sequence")
	}
	stock, err := Inventory(ctx, db, "shop", "widget", -1, false, nil)
	if err != nil || stock["available"] != 3 {
		t.Fatalf("inventory %v %v", stock, err)
	}
	for _, action := range []string{"cancel", "ship"} {
		req.RequestKey = action
		next, err := CreateOrder(ctx, db, "shop", user.ID, req, true)
		if err != nil {
			t.Fatal(err)
		}
		if action == "ship" {
			p, err := CreatePayment(ctx, db, NewMockPaymentProvider(), "shop", user.ID, next.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = HandlePaymentWebhook(ctx, db, "shop", p.ID, "paid", "demo"); err != nil {
				t.Fatal(err)
			}
		}
		if _, err = Operate(ctx, db, "shop", next.ID, action, "carrier", "tracking", false, nil); err != nil {
			t.Fatal(err)
		}
		if _, err = Operate(ctx, db, "shop", next.ID, action, "carrier", "tracking", false, nil); err == nil {
			t.Fatal("duplicate transition accepted")
		}
		if action == "ship" {
			if _, err = Operate(ctx, db, "shop", next.ID, "complete", "", "", false, nil); err != nil {
				t.Fatal(err)
			}
		}
	}
}
