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
