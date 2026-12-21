CREATE TABLE m_commerce__provider_events (
    site VARCHAR(128) NOT NULL,
    provider VARCHAR(32) NOT NULL,
    provider_trade_no VARCHAR(128) NOT NULL,
    event_kind VARCHAR(32) NOT NULL,
    payment_id VARCHAR(64) NOT NULL,
    order_no VARCHAR(64) NOT NULL,
    amount_minor BIGINT NOT NULL,
    currency VARCHAR(16) NOT NULL,
    created_at BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, provider, provider_trade_no, event_kind)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE m_commerce__payment_anomalies (
    site VARCHAR(128) NOT NULL,
    anomaly_id VARCHAR(64) NOT NULL,
    order_no VARCHAR(64) NOT NULL,
    payment_id VARCHAR(64) NOT NULL,
    reason VARCHAR(128) NOT NULL,
    created_at BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, anomaly_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
