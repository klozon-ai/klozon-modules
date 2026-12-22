# commerce

Declarative business module for Klozon commerce workflows: cart, tracked inventory, stock reservations, multi-item checkout (direct and from cart), member-isolated order queries, cancellation with single-release inventory restore, and fulfillment (`ship` / `complete`).

Zero Go code, zero external runtime dependencies. All state lives in `m_commerce__*` tables managed via module migrations and executed through `klz`'s generic `/api/v1/ext/{id}` engine.

## Product Schema Requirement

The site's `schemas/product.yaml` must provide published records with:
- `slug` (string)
- `title` (string)
- `price` (number, converted with fixed-point scale 2 into integer minor units)
- `currency` (string, e.g. `CNY`, `USD`)

## Capabilities & Authorization

- Capability gate: `commerce` (must be enabled in `site_config.capabilities`).
- Member routes (`cart`, `add`, `setQuantity`, `remove`, `checkout`, `checkoutCart`, `orders`, `order`, `orderItems`, `cancel`) require `subject: required` with a site-selected `delegate` proxy identity.
- Inventory adjustments (`adjustStock`) and cart item removals (`remove`) require independent approval (`approvalPermission`).
- Works fully offline without any payment channel configured; payment adapter integration layers cleanly on top of `m_commerce__payments` and `m_commerce__payment_sessions`.

## Payment reconciliation (1.1.0)

Grant `commerce:payment:reconcile` only to the server settlement worker. The
`paymentContext` action returns versions and amount for one payment, with no
customer fields. The QR checkout integration uses paymentId as sessionId.
Keep channel credentials out of module parameters. Payment notifications
must be verified by the provider adapter before recording a transition.
Only an independently approved requestRefund may start a full refund.

## Partial refunds and ledger (1.2.0)

Apply migration 0003 and reselect the reviewed routes before accepting payments.
New settlements initialize a refundable balance. Pre-upgrade payments with no
balance keep the original full-refund path. No balance is inferred from old orders.
Use refundBalance only for paid or partially refunded payments. The remaining
amount excludes in-flight partial refunds. The original full-refund path does
not use that balance.

requestPartialRefund requires independent refund approval, the current order,
payment and balance versions, the current payment status (paid or partial),
a positive CNY amount in fen and a fresh refund ID (r + 31 lowercase hex digits).
Use the same ID for all retries. A pending refund holds the order in refunding
and the payment in partial_pending. A confirmed partial refund returns the
order to paid without releasing inventory. Only recordFinalRefund with zero
remaining balance releases the held inventory. Do not use the legacy full
refund action after a partial refund. Request the outstanding balance instead.
Only unshipped paid orders are eligible. If the channel result is unknown or
failed, keep the hold and reconcile before manual intervention.

Grant ledgerEvents only to a private reconciliation worker. It returns events
in the half-open interval [startAt, endAt) by local recording time in Unix
seconds. A truncated response requires a smaller time range. Never expose
ledger, refund or payment context queries to an untrusted client.
