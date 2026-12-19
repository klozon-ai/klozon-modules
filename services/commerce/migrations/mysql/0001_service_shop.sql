-- Track B: Strongly-typed commerce & member business tables (MySQL).

CREATE TABLE IF NOT EXISTS svc_shop_users (
    id VARCHAR(191) PRIMARY KEY,
    site VARCHAR(128) NOT NULL,
    email VARCHAR(191) NOT NULL,
    name VARCHAR(255) NOT NULL DEFAULT '',
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(64) NOT NULL DEFAULT 'member',
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY svc_shop_idx_users_site_email (site, email)
);

CREATE TABLE IF NOT EXISTS svc_shop_carts (
    id VARCHAR(191) PRIMARY KEY,
    site VARCHAR(128) NOT NULL,
    user_id VARCHAR(191) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY svc_shop_idx_carts_site_user (site, user_id),
    CONSTRAINT svc_shop_fk_carts_user FOREIGN KEY (user_id) REFERENCES svc_shop_users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS svc_shop_cart_items (
    id VARCHAR(191) PRIMARY KEY,
    cart_id VARCHAR(191) NOT NULL,
    product_slug VARCHAR(191) NOT NULL,
    quantity INT NOT NULL DEFAULT 1,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY svc_shop_idx_cart_items_cart_product (cart_id, product_slug),
    CONSTRAINT svc_shop_fk_cart_items_cart FOREIGN KEY (cart_id) REFERENCES svc_shop_carts(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS svc_shop_orders (
    id VARCHAR(191) PRIMARY KEY,
    order_no VARCHAR(128) NOT NULL,
    site VARCHAR(128) NOT NULL,
    user_id VARCHAR(191) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    currency VARCHAR(16) NOT NULL DEFAULT 'CNY',
    total_amount DOUBLE NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_orders_order_no (order_no),
    KEY svc_shop_idx_orders_site_user (site, user_id),
    KEY svc_shop_idx_orders_status (status),
    CONSTRAINT svc_shop_fk_orders_user FOREIGN KEY (user_id) REFERENCES svc_shop_users(id)
);

CREATE TABLE IF NOT EXISTS svc_shop_order_items (
    id VARCHAR(191) PRIMARY KEY,
    order_id VARCHAR(191) NOT NULL,
    product_id VARCHAR(191) NOT NULL,
    product_slug VARCHAR(191) NOT NULL,
    product_title VARCHAR(512) NOT NULL,
    unit_price DOUBLE NOT NULL,
    quantity INT NOT NULL,
    subtotal DOUBLE NOT NULL,
    KEY svc_shop_idx_order_items_order_id (order_id),
    CONSTRAINT svc_shop_fk_order_items_order FOREIGN KEY (order_id) REFERENCES svc_shop_orders(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS svc_shop_payments (
    id VARCHAR(191) PRIMARY KEY,
    order_id VARCHAR(191) NOT NULL,
    site VARCHAR(128) NOT NULL,
    provider VARCHAR(64) NOT NULL,
    provider_tx_id VARCHAR(191) NOT NULL DEFAULT '',
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    amount DOUBLE NOT NULL,
    currency VARCHAR(16) NOT NULL DEFAULT 'CNY',
    paid_at VARCHAR(64) NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY svc_shop_idx_payments_order_id (order_id),
    CONSTRAINT svc_shop_fk_payments_order FOREIGN KEY (order_id) REFERENCES svc_shop_orders(id)
);
