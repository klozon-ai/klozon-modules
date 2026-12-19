-- Track B: Strongly-typed commerce & member business tables (PostgreSQL).

CREATE TABLE IF NOT EXISTS svc_shop_users (
    id TEXT PRIMARY KEY,
    site TEXT NOT NULL,
    email TEXT NOT NULL,
    name TEXT NOT NULL DEFAULT '',
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'member',
    status TEXT NOT NULL DEFAULT 'active',
    created_at TEXT NOT NULL DEFAULT to_char(NOW() AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT NOT NULL DEFAULT to_char(NOW() AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI:SS')
);

CREATE UNIQUE INDEX IF NOT EXISTS svc_shop_idx_users_site_email
    ON svc_shop_users (site, email);

CREATE TABLE IF NOT EXISTS svc_shop_carts (
    id TEXT PRIMARY KEY,
    site TEXT NOT NULL,
    user_id TEXT NOT NULL REFERENCES svc_shop_users(id) ON DELETE CASCADE,
    created_at TEXT NOT NULL DEFAULT to_char(NOW() AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT NOT NULL DEFAULT to_char(NOW() AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI:SS')
);

CREATE UNIQUE INDEX IF NOT EXISTS svc_shop_idx_carts_site_user
    ON svc_shop_carts (site, user_id);

CREATE TABLE IF NOT EXISTS svc_shop_cart_items (
    id TEXT PRIMARY KEY,
    cart_id TEXT NOT NULL REFERENCES svc_shop_carts(id) ON DELETE CASCADE,
    product_slug TEXT NOT NULL,
    quantity INTEGER NOT NULL DEFAULT 1,
    created_at TEXT NOT NULL DEFAULT to_char(NOW() AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT NOT NULL DEFAULT to_char(NOW() AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI:SS')
);

CREATE UNIQUE INDEX IF NOT EXISTS svc_shop_idx_cart_items_cart_product
    ON svc_shop_cart_items (cart_id, product_slug);

CREATE TABLE IF NOT EXISTS svc_shop_orders (
    id TEXT PRIMARY KEY,
    order_no TEXT NOT NULL UNIQUE,
    site TEXT NOT NULL,
    user_id TEXT NOT NULL REFERENCES svc_shop_users(id),
    status TEXT NOT NULL DEFAULT 'pending',
    currency TEXT NOT NULL DEFAULT 'CNY',
    total_amount DOUBLE PRECISION NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT to_char(NOW() AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT NOT NULL DEFAULT to_char(NOW() AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI:SS')
);

CREATE INDEX IF NOT EXISTS svc_shop_idx_orders_site_user
    ON svc_shop_orders (site, user_id);

CREATE INDEX IF NOT EXISTS svc_shop_idx_orders_status
    ON svc_shop_orders (status);

CREATE TABLE IF NOT EXISTS svc_shop_order_items (
    id TEXT PRIMARY KEY,
    order_id TEXT NOT NULL REFERENCES svc_shop_orders(id) ON DELETE CASCADE,
    product_id TEXT NOT NULL,
    product_slug TEXT NOT NULL,
    product_title TEXT NOT NULL,
    unit_price DOUBLE PRECISION NOT NULL,
    quantity INTEGER NOT NULL,
    subtotal DOUBLE PRECISION NOT NULL
);

CREATE INDEX IF NOT EXISTS svc_shop_idx_order_items_order_id
    ON svc_shop_order_items (order_id);

CREATE TABLE IF NOT EXISTS svc_shop_payments (
    id TEXT PRIMARY KEY,
    order_id TEXT NOT NULL REFERENCES svc_shop_orders(id),
    site TEXT NOT NULL,
    provider TEXT NOT NULL,
    provider_tx_id TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'pending',
    amount DOUBLE PRECISION NOT NULL,
    currency TEXT NOT NULL DEFAULT 'CNY',
    paid_at TEXT,
    created_at TEXT NOT NULL DEFAULT to_char(NOW() AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT NOT NULL DEFAULT to_char(NOW() AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI:SS')
);

CREATE INDEX IF NOT EXISTS svc_shop_idx_payments_order_id
    ON svc_shop_payments (order_id);
