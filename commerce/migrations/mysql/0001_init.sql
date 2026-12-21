CREATE TABLE m_commerce__carts (
    site VARCHAR(128) NOT NULL,
    subject VARCHAR(128) NOT NULL,
    updated_at BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, subject)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE m_commerce__cart_items (
    site VARCHAR(128) NOT NULL,
    subject VARCHAR(128) NOT NULL,
    product_slug VARCHAR(128) NOT NULL,
    quantity INTEGER NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, subject, product_slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE m_commerce__inventory (
    site VARCHAR(128) NOT NULL,
    product_slug VARCHAR(128) NOT NULL,
    available INTEGER NOT NULL,
    reserved INTEGER NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, product_slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE m_commerce__orders (
    site VARCHAR(128) NOT NULL,
    order_no VARCHAR(64) NOT NULL,
    subject VARCHAR(128) NOT NULL,
    status VARCHAR(32) NOT NULL,
    currency VARCHAR(16) NOT NULL,
    total_minor BIGINT NOT NULL,
    recipient VARCHAR(128) NOT NULL,
    address VARCHAR(512) NOT NULL,
    phone VARCHAR(64) NOT NULL,
    carrier VARCHAR(64) NOT NULL DEFAULT '',
    tracking_no VARCHAR(128) NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, order_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE m_commerce__order_items (
    site VARCHAR(128) NOT NULL,
    order_no VARCHAR(64) NOT NULL,
    subject VARCHAR(128) NOT NULL,
    product_slug VARCHAR(128) NOT NULL,
    title VARCHAR(256) NOT NULL,
    unit_price_minor BIGINT NOT NULL,
    currency VARCHAR(16) NOT NULL,
    quantity INTEGER NOT NULL,
    line_total_minor BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, order_no, product_slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE m_commerce__stock_reservations (
    site VARCHAR(128) NOT NULL,
    order_no VARCHAR(64) NOT NULL,
    subject VARCHAR(128) NOT NULL,
    product_slug VARCHAR(128) NOT NULL,
    quantity INTEGER NOT NULL,
    status VARCHAR(32) NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, order_no, product_slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE m_commerce__order_operations (
    site VARCHAR(128) NOT NULL,
    op_id VARCHAR(64) NOT NULL,
    order_no VARCHAR(64) NOT NULL,
    action VARCHAR(32) NOT NULL,
    created_at BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, op_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE m_commerce__payments (
    site VARCHAR(128) NOT NULL,
    payment_id VARCHAR(64) NOT NULL,
    order_no VARCHAR(64) NOT NULL,
    provider VARCHAR(32) NOT NULL,
    provider_trade_no VARCHAR(128) NOT NULL,
    currency VARCHAR(16) NOT NULL,
    amount_minor BIGINT NOT NULL,
    status VARCHAR(32) NOT NULL,
    created_at BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, payment_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE m_commerce__payment_sessions (
    site VARCHAR(128) NOT NULL,
    session_id VARCHAR(64) NOT NULL,
    payment_id VARCHAR(64) NOT NULL,
    order_no VARCHAR(64) NOT NULL,
    provider VARCHAR(32) NOT NULL,
    session_ref VARCHAR(256) NOT NULL,
    expires_at BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, session_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
