CREATE TABLE m_commerce__refund_balances (
    site VARCHAR(128) NOT NULL,
    payment_id VARCHAR(64) NOT NULL,
    order_no VARCHAR(64) NOT NULL,
    remaining BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, payment_id)
);

CREATE TABLE m_commerce__refunds (
    site VARCHAR(128) NOT NULL,
    refund_id VARCHAR(64) NOT NULL,
    payment_id VARCHAR(64) NOT NULL,
    order_no VARCHAR(64) NOT NULL,
    amount_minor BIGINT NOT NULL,
    status VARCHAR(32) NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, refund_id)
);
