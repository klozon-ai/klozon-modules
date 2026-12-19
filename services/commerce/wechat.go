package commerce

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/google/uuid"
	store "github.com/klozon-ai/klozon/service"
	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/core/auth/verifiers"
	"github.com/wechatpay-apiv3/wechatpay-go/core/notify"
	"github.com/wechatpay-apiv3/wechatpay-go/core/option"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/native"
	refund "github.com/wechatpay-apiv3/wechatpay-go/services/refunddomestic"
	"github.com/wechatpay-apiv3/wechatpay-go/utils"
)

type WeChat struct {
	site, app, merchant, callback string
	pay                           native.NativeApiService
	refunds                       refund.RefundsApiService
	notifications                 *notify.Handler
}

func NewWeChat(ctx context.Context) (*WeChat, error) {
	get := func(k string) string { return strings.TrimSpace(os.Getenv("SHOP_WECHAT_" + k)) }
	w := &WeChat{site: get("SITE"), app: get("APP_ID"), merchant: get("MCH_ID"), callback: get("NOTIFY_URL")}
	u, err := url.Parse(w.callback)
	if w.site == "" || w.app == "" || w.merchant == "" || get("SERIAL") == "" || get("PUBLIC_KEY_ID") == "" || err != nil || u.Scheme != "https" || u.Host == "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return nil, errors.New("incomplete WeChat merchant or HTTPS callback configuration")
	}
	key, err := utils.LoadPrivateKeyWithPath(get("PRIVATE_KEY_FILE"))
	if err != nil {
		return nil, errors.New("cannot load WeChat merchant key")
	}
	pub, err := utils.LoadPublicKeyWithPath(get("PUBLIC_KEY_FILE"))
	if err != nil {
		return nil, errors.New("cannot load WeChat Pay public key")
	}
	client, err := core.NewClient(ctx, option.WithWechatPayPublicKeyAuthCipher(w.merchant, get("SERIAL"), key, get("PUBLIC_KEY_ID"), pub))
	if err != nil {
		return nil, errors.New("cannot initialize WeChat Pay client")
	}
	w.pay.Client = client
	w.refunds.Client = client
	w.notifications, err = notify.NewRSANotifyHandler(get("API_V3_KEY"), verifiers.NewSHA256WithRSAPubkeyVerifier(get("PUBLIC_KEY_ID"), *pub))
	if err != nil {
		return nil, errors.New("invalid WeChat API v3 key")
	}
	return w, nil
}
func (w *WeChat) Name() string { return "wechat" }
func (w *WeChat) CreateIntent(ctx context.Context, in PaymentIntentRequest) (*PaymentIntentResult, error) {
	amount, err := cents(in.Amount)
	if err != nil || in.Currency != "CNY" || in.Site != w.site {
		return nil, ErrInvalidInput
	}
	resp, _, err := w.pay.Prepay(ctx, native.PrepayRequest{Appid: &w.app, Mchid: &w.merchant, Description: core.String("Order " + in.OrderNo), OutTradeNo: &in.OrderNo, NotifyUrl: &w.callback, Attach: &in.PaymentID, Amount: &native.Amount{Total: &amount, Currency: &in.Currency}})
	if err != nil || resp == nil || resp.CodeUrl == nil || !strings.HasPrefix(*resp.CodeUrl, "weixin://") {
		return nil, errors.New("WeChat Native prepay failed; reconcile this order before retry")
	}
	return &PaymentIntentResult{Provider: w.Name(), CodeURL: *resp.CodeUrl, Status: "pending"}, nil
}

// Store one stable merchant order and payment reference before any network I/O.
func nativePayment(ctx context.Context, db store.DB, w *WeChat, site, user, id string) (*Payment, error) {
	if site != w.site {
		return nil, ErrInvalidInput
	}
	tx, err := db.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	q := "SELECT order_no,status,total_amount,currency FROM svc_shop_orders WHERE id=? AND site=? AND user_id=?"
	if db.Dialect() != store.DialectSQLite {
		q += " FOR UPDATE"
	}
	var no, status string
	p := &Payment{OrderID: id, Site: site, Provider: w.Name(), Status: "pending"}
	err = tx.QueryRowContext(ctx, q, id, site, user).Scan(&no, &status, &p.Amount, &p.Currency)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if status != "pending" || p.Currency != "CNY" {
		return nil, ErrInvalidState
	}
	err = tx.QueryRowContext(ctx, "SELECT payment_id,code_url FROM svc_shop_payment_sessions WHERE order_id=?", id).Scan(&p.ID, &p.CodeURL)
	if errors.Is(err, sql.ErrNoRows) {
		p.ID = uuid.NewString()
		if _, err = tx.ExecContext(ctx, "INSERT INTO svc_shop_payments(id,order_id,site,provider,status,amount,currency) VALUES(?,?,?,'wechat','pending',?,?)", p.ID, id, site, p.Amount, p.Currency); err != nil {
			return nil, err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO svc_shop_payment_sessions(order_id,payment_id,code_url) VALUES(?,?,'')", id, p.ID); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	if p.CodeURL != "" {
		return p, nil
	}
	intent, err := w.CreateIntent(ctx, PaymentIntentRequest{OrderID: id, OrderNo: no, PaymentID: p.ID, Site: site, Amount: p.Amount, Currency: p.Currency})
	if err != nil {
		return nil, err
	}
	p.CodeURL = intent.CodeURL
	_, err = db.ExecContext(ctx, "UPDATE svc_shop_payment_sessions SET code_url=? WHERE payment_id=?", p.CodeURL, p.ID)
	return p, err
}

func (w *WeChat) settle(ctx context.Context, db store.DB, t *payments.Transaction) (*WebhookResult, error) {
	if t == nil || t.Mchid == nil || *t.Mchid != w.merchant || t.Appid == nil || *t.Appid != w.app || t.TradeState == nil || *t.TradeState != "SUCCESS" || t.TransactionId == nil || *t.TransactionId == "" || t.OutTradeNo == nil || t.Attach == nil || t.Amount == nil || t.Amount.Total == nil || t.Amount.Currency == nil || *t.Amount.Currency != "CNY" {
		return nil, ErrInvalidInput
	}
	var amount float64
	var reference string
	err := db.QueryRowContext(ctx, `SELECT p.amount,p.provider_tx_id FROM svc_shop_payments p JOIN svc_shop_orders o ON o.id=p.order_id JOIN svc_shop_payment_sessions s ON s.payment_id=p.id WHERE p.id=? AND p.provider='wechat' AND p.site=? AND o.site=? AND o.order_no=? AND o.currency='CNY' AND p.currency=o.currency AND p.amount=o.total_amount`, *t.Attach, w.site, w.site, *t.OutTradeNo).Scan(&amount, &reference)
	if err != nil {
		return nil, ErrNotFound
	}
	value, err := cents(amount)
	if err != nil || value != *t.Amount.Total || reference != "" && reference != *t.TransactionId {
		return nil, ErrInvalidState
	}
	return HandlePaymentWebhook(ctx, db, w.site, *t.Attach, "paid", *t.TransactionId)
}

func (w *WeChat) callbackPayment(db store.DB, r *http.Request) error {
	var t payments.Transaction
	event, err := w.notifications.ParseNotifyRequest(r.Context(), r, &t)
	if err != nil || event.EventType != "TRANSACTION.SUCCESS" {
		return ErrInvalidInput
	}
	_, err = w.settle(r.Context(), db, &t)
	return err
}

func (w *WeChat) trade(ctx context.Context, db store.DB, no string, closeOrder bool) (string, error) {
	t, _, err := w.pay.QueryOrderByOutTradeNo(ctx, native.QueryOrderByOutTradeNoRequest{OutTradeNo: &no, Mchid: &w.merchant})
	if err != nil || t == nil || t.Mchid == nil || *t.Mchid != w.merchant || t.Appid == nil || *t.Appid != w.app || t.TradeState == nil || t.OutTradeNo == nil || *t.OutTradeNo != no {
		return "", errors.New("WeChat order query failed")
	}
	if *t.TradeState == "SUCCESS" {
		_, err = w.settle(ctx, db, t)
		return "paid", err
	}
	if *t.TradeState == "CLOSED" {
		return "closed", nil
	}
	if !closeOrder {
		return *t.TradeState, nil
	}
	if *t.TradeState != "NOTPAY" {
		return "", ErrInvalidState
	}
	_, err = w.pay.CloseOrder(ctx, native.CloseOrderRequest{OutTradeNo: &no, Mchid: &w.merchant})
	if err != nil {
		return "", errors.New("WeChat order closure not confirmed")
	}
	return "closed", nil
}

func (w *WeChat) refund(ctx context.Context, no, reference string, total int64, query bool) (string, error) {
	var r *refund.Refund
	var err error
	if query {
		r, _, err = w.refunds.QueryByOutRefundNo(ctx, refund.QueryByOutRefundNoRequest{OutRefundNo: &reference})
	} else {
		r, _, err = w.refunds.Create(ctx, refund.CreateRequest{OutTradeNo: &no, OutRefundNo: &reference, Amount: &refund.AmountReq{Refund: &total, Total: &total, Currency: core.String("CNY")}})
	}
	if err != nil || r == nil || r.OutRefundNo == nil || *r.OutRefundNo != reference || r.OutTradeNo == nil || *r.OutTradeNo != no || r.Status == nil || r.Amount == nil || r.Amount.Total == nil || *r.Amount.Total != total || r.Amount.Refund == nil || *r.Amount.Refund != total || r.Amount.Currency == nil || *r.Amount.Currency != "CNY" {
		return "", errors.New("unconfirmed WeChat refund; query the same refund number")
	}
	return string(*r.Status), nil
}

func (h *Handler) Configure(ctx context.Context, strict bool, providerName string) error {
	switch providerName {
	case "wechat":
		if len(os.Getenv("SHOP_SESSION_SECRET")) < 32 {
			return fmt.Errorf("SHOP_SESSION_SECRET must be at least 32 bytes for WeChat Pay")
		}
		provider, err := NewWeChat(ctx)
		if err != nil {
			return err
		}
		h.payment = provider
	case "mock":
		if strict {
			return errors.New("mock payments disabled in strict mode")
		}
		h.payment = NewMockPaymentProvider()
	case "", "disabled":
		h.payment = nil
	default:
		return errors.New("unknown payment provider")
	}
	return nil
}
func (h *Handler) ProviderName(site string) string {
	if h.payment == nil {
		return "disabled"
	}
	if w, ok := h.payment.(*WeChat); ok && w.site != site {
		return "disabled"
	}
	return h.payment.Name()
}
func (h *Handler) WebhookSite() string {
	if w, ok := h.payment.(*WeChat); ok {
		return w.site
	}
	return ""
}
