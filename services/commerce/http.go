package commerce

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"encoding/base64"
	store "github.com/klozon-ai/klozon/service"
	"github.com/skip2/go-qrcode"
)

const maxJSONBodyBytes int64 = 64 << 10 // 64 KiB

// Handler exposes Track B HTTP handlers for member authentication and commerce operations.
type Handler struct {
	db            store.DB
	sessionSecret []byte
	sessionTTL    time.Duration
	webhookSecret []byte
	payment       PaymentProvider
}

// NewHandler constructs a commerce HTTP Handler.
func NewHandler(db store.DB, secret []byte, provider PaymentProvider) *Handler {
	if len(secret) == 0 {
		if envSecret := os.Getenv("SHOP_SESSION_SECRET"); envSecret != "" {
			secret = []byte(envSecret)
		} else {
			secret = NewRandomSecret()
		}
	}
	if provider == nil && os.Getenv("SHOP_PAYMENT_PROVIDER") == "mock" {
		provider = NewMockPaymentProvider()
	}
	var webhookSecret []byte
	if envWebhookSecret := strings.TrimSpace(os.Getenv("SHOP_PAYMENT_WEBHOOK_SECRET")); envWebhookSecret != "" {
		webhookSecret = []byte(envWebhookSecret)
	}
	return &Handler{
		db:            db,
		sessionSecret: secret,
		sessionTTL:    defaultSessionTTL,
		webhookSecret: webhookSecret,
		payment:       provider,
	}
}

// SetSessionTTL overrides the member session token lifetime for new logins and registrations.
func (h *Handler) SetSessionTTL(ttl time.Duration) {
	if ttl > 0 {
		h.sessionTTL = ttl
	}
}

// HandleRegister handles POST /api/v1/auth/register.
func (h *Handler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	site := requestSite(r)
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Name     string `json:"name"`
	}
	if err := decodeJSONBody(w, r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_BODY", "invalid JSON request body")
		return
	}

	user, err := RegisterUser(r.Context(), h.db, site, req.Email, req.Password, req.Name)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			writeJSONError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		case errors.Is(err, ErrEmailExists):
			writeJSONError(w, http.StatusConflict, "EMAIL_EXISTS", err.Error())
		default:
			writeJSONError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}
		return
	}

	tok, err := SignSessionToken(user, h.sessionSecret, h.sessionTTL)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	writeJSONSuccess(w, http.StatusCreated, &AuthResult{Token: tok, User: user})
}

// HandleLogin handles POST /api/v1/auth/login.
func (h *Handler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	site := requestSite(r)
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSONBody(w, r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_BODY", "invalid JSON request body")
		return
	}

	res, err := LoginUserWithTTL(r.Context(), h.db, site, req.Email, req.Password, h.sessionSecret, h.sessionTTL)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			writeJSONError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", err.Error())
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	writeJSONSuccess(w, http.StatusOK, res)
}

// HandleMe handles GET /api/v1/auth/me.
func (h *Handler) HandleMe(w http.ResponseWriter, r *http.Request) {
	_, user, ok := h.authenticateRequest(w, r)
	if !ok {
		return
	}
	writeJSONSuccess(w, http.StatusOK, user)
}

// HandleGetCart handles GET /api/v1/carts.
func (h *Handler) HandleGetCart(w http.ResponseWriter, r *http.Request) {
	claims, _, ok := h.authenticateRequest(w, r)
	if !ok {
		return
	}
	cart, err := GetOrCreateCart(r.Context(), h.db, claims.Site, claims.UserID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	writeJSONSuccess(w, http.StatusOK, cart)
}

// HandleAddCartItem handles POST /api/v1/carts/items.
func (h *Handler) HandleAddCartItem(w http.ResponseWriter, r *http.Request) {
	claims, _, ok := h.authenticateRequest(w, r)
	if !ok {
		return
	}
	var req struct {
		ProductSlug string `json:"productSlug"`
		Quantity    int    `json:"quantity"`
	}
	if err := decodeJSONBody(w, r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_BODY", "invalid JSON request body")
		return
	}
	cart, err := AddCartItem(r.Context(), h.db, claims.Site, claims.UserID, req.ProductSlug, req.Quantity)
	if err != nil {
		h.writeDomainError(w, err)
		return
	}
	writeJSONSuccess(w, http.StatusOK, cart)
}

// HandleRemoveCartItem handles DELETE /api/v1/carts/items/{slug}.
func (h *Handler) HandleRemoveCartItem(w http.ResponseWriter, r *http.Request) {
	claims, _, ok := h.authenticateRequest(w, r)
	if !ok {
		return
	}
	slug := r.PathValue("slug")
	cart, err := RemoveCartItem(r.Context(), h.db, claims.Site, claims.UserID, slug)
	if err != nil {
		h.writeDomainError(w, err)
		return
	}
	writeJSONSuccess(w, http.StatusOK, cart)
}

// HandleCreateOrder handles POST /api/v1/orders.
func (h *Handler) HandleCreateOrder(w http.ResponseWriter, r *http.Request) {
	claims, _, ok := h.authenticateRequest(w, r)
	if !ok {
		return
	}
	var checkout Checkout
	if r.Body != nil && r.ContentLength != 0 {
		if err := decodeJSONBody(w, r, &checkout); err != nil {
			writeJSONError(w, 400, "INVALID_BODY", "invalid checkout")
			return
		}
	}
	wx, wechat := h.payment.(*WeChat)
	if checkout.Items != nil && h.payment == nil {
		writeJSONError(w, 503, "PAYMENT_DISABLED", "payment provider unavailable")
		return
	}
	if wechat && wx.site != claims.Site {
		writeJSONError(w, 403, "SITE_MISMATCH", "wrong merchant site")
		return
	}
	order, err := CreateOrder(r.Context(), h.db, claims.Site, claims.UserID, checkout, wechat)
	if err != nil {
		h.writeDomainError(w, err)
		return
	}
	writeJSONSuccess(w, http.StatusCreated, order)
}

// HandleListOrders handles GET /api/v1/orders.
func (h *Handler) HandleListOrders(w http.ResponseWriter, r *http.Request) {
	claims, _, ok := h.authenticateRequest(w, r)
	if !ok {
		return
	}
	orders, err := ListOrders(r.Context(), h.db, claims.Site, claims.UserID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	writeJSONSuccess(w, http.StatusOK, orders)
}

// HandleGetOrder handles GET /api/v1/orders/{id}.
func (h *Handler) HandleGetOrder(w http.ResponseWriter, r *http.Request) {
	claims, _, ok := h.authenticateRequest(w, r)
	if !ok {
		return
	}
	order, err := GetOrder(r.Context(), h.db, claims.Site, claims.UserID, r.PathValue("id"))
	if err != nil {
		h.writeDomainError(w, err)
		return
	}
	writeJSONSuccess(w, http.StatusOK, order)
}

// HandleCreatePayment handles POST /api/v1/payments.
func (h *Handler) HandleCreatePayment(w http.ResponseWriter, r *http.Request) {
	claims, _, ok := h.authenticateRequest(w, r)
	if !ok {
		return
	}
	var req struct {
		OrderID string `json:"orderId"`
	}
	if err := decodeJSONBody(w, r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_BODY", "invalid JSON request body")
		return
	}
	if h.payment == nil {
		writeJSONError(w, 503, "PAYMENT_DISABLED", "configure a payment provider")
		return
	}
	payment, err := CreatePayment(r.Context(), h.db, h.payment, claims.Site, claims.UserID, req.OrderID)
	if err != nil {
		h.writeDomainError(w, err)
		return
	}
	if payment.CodeURL != "" {
		png, err := qrcode.Encode(payment.CodeURL, qrcode.Medium, 288)
		if err != nil {
			writeJSONError(w, 500, "QR_FAILED", "cannot render payment QR")
			return
		}
		payment.QRCode = "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
	}
	writeJSONSuccess(w, http.StatusCreated, payment)
}

// HandlePaymentWebhook handles POST /api/v1/payments/webhook idempotently.
// Requests must carry a valid HMAC-SHA256 X-Klz-Signature ("sha256=<hex>").
// When SHOP_PAYMENT_WEBHOOK_SECRET is unset the endpoint fails closed.
func (h *Handler) HandlePaymentWebhook(w http.ResponseWriter, r *http.Request) {
	if wx, ok := h.payment.(*WeChat); ok {
		r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
		if err := wx.callbackPayment(h.db, r); err != nil {
			writeJSONError(w, 400, "PAYMENT_REJECTED", "invalid or unconfirmed payment")
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if h.payment == nil || len(h.webhookSecret) == 0 {
		writeJSONError(w, http.StatusServiceUnavailable, "WEBHOOK_DISABLED", "payment webhook secret is not configured")
		return
	}
	rawBody, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxJSONBodyBytes))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_BODY", "invalid request body")
		return
	}
	if !verifyWebhookSignature(rawBody, r.Header.Get("X-Klz-Signature"), h.webhookSecret) {
		writeJSONError(w, http.StatusUnauthorized, "INVALID_SIGNATURE", "invalid or missing webhook signature")
		return
	}

	site := requestSite(r)
	var req struct {
		PaymentID    string `json:"paymentId"`
		Status       string `json:"status"`
		ProviderTxID string `json:"providerTxId"`
	}
	if err := json.Unmarshal(rawBody, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_BODY", "invalid JSON request body")
		return
	}
	res, err := HandlePaymentWebhook(r.Context(), h.db, site, req.PaymentID, req.Status, req.ProviderTxID)
	if err != nil {
		h.writeDomainError(w, err)
		return
	}
	writeJSONSuccess(w, http.StatusOK, res)
}

func verifyWebhookSignature(body []byte, sigHeader string, secret []byte) bool {
	if len(secret) == 0 {
		return false
	}
	sigHex, ok := strings.CutPrefix(strings.TrimSpace(sigHeader), "sha256=")
	if !ok || sigHex == "" {
		return false
	}
	got, err := hex.DecodeString(sigHex)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}

func (h *Handler) writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrEmptyCart):
		writeJSONError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	case errors.Is(err, ErrNotFound):
		writeJSONError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, ErrInvalidState):
		writeJSONError(w, http.StatusConflict, "INVALID_STATE", err.Error())
	default:
		writeJSONError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
}

func (h *Handler) authenticateRequest(w http.ResponseWriter, r *http.Request) (*SessionClaims, *User, bool) {
	authz := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(authz) <= 7 || !strings.EqualFold(authz[:7], "Bearer ") {
		writeJSONError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing bearer token")
		return nil, nil, false
	}
	tokenStr := strings.TrimSpace(authz[7:])
	claims, err := VerifySessionToken(tokenStr, h.sessionSecret)
	if err != nil {
		writeJSONError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired session token")
		return nil, nil, false
	}
	site := requestSite(r)
	if claims.Site != site {
		writeJSONError(w, http.StatusUnauthorized, "UNAUTHORIZED", "session token site mismatch")
		return nil, nil, false
	}
	// Re-check user status so suspended or deleted accounts lose access immediately.
	user, err := GetUserByID(r.Context(), h.db, claims.Site, claims.UserID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeJSONError(w, http.StatusUnauthorized, "UNAUTHORIZED", "user is inactive or not found")
			return nil, nil, false
		}
		writeJSONError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return nil, nil, false
	}
	return claims, user, true
}

func decodeJSONBody(w http.ResponseWriter, r *http.Request, dst any) error {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)).Decode(dst)
}

func requestSite(r *http.Request) string {
	return normalizeSite(r.URL.Query().Get("site"))
}

func writeJSONSuccess(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":    true,
		"data":  data,
		"error": nil,
	})
}

func writeJSONError(w http.ResponseWriter, status int, code, message string) {
	if status >= http.StatusInternalServerError && code == "INTERNAL_ERROR" {
		log.Printf("klz commerce internal error: %s", message)
		message = "internal server error"
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":   false,
		"data": nil,
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
