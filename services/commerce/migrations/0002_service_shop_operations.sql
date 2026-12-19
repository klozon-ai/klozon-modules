CREATE TABLE IF NOT EXISTS svc_shop_inventory (
    site VARCHAR(128) NOT NULL,
    product_slug VARCHAR(191) NOT NULL,
    available INTEGER NOT NULL,
    PRIMARY KEY (site, product_slug),
    CHECK (available >= 0)
);
CREATE TABLE IF NOT EXISTS svc_shop_order_operations (
    order_id VARCHAR(191) PRIMARY KEY,
    site VARCHAR(128) NOT NULL,
    user_id VARCHAR(191) NOT NULL,
    request_key VARCHAR(96) NOT NULL,
    shipping TEXT NOT NULL,
    carrier VARCHAR(128) NOT NULL DEFAULT '',
    tracking VARCHAR(128) NOT NULL DEFAULT '',
    refund_id VARCHAR(64) NOT NULL DEFAULT '',
    UNIQUE (site,user_id,request_key),
    FOREIGN KEY (order_id) REFERENCES svc_shop_orders(id)
);
CREATE TABLE IF NOT EXISTS svc_shop_stock_reservations (
    order_id VARCHAR(191) NOT NULL,
    product_slug VARCHAR(191) NOT NULL,
    quantity INTEGER NOT NULL,
    PRIMARY KEY (order_id,product_slug),
    FOREIGN KEY (order_id) REFERENCES svc_shop_orders(id)
);
CREATE TABLE IF NOT EXISTS svc_shop_payment_sessions (
    order_id VARCHAR(191) PRIMARY KEY,
    payment_id VARCHAR(191) NOT NULL UNIQUE,
    code_url TEXT NOT NULL,
    FOREIGN KEY (order_id) REFERENCES svc_shop_orders(id),
    FOREIGN KEY (payment_id) REFERENCES svc_shop_payments(id)
);
