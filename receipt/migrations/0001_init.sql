CREATE TABLE m_receipt__records (
    site VARCHAR(128) NOT NULL,
    receipt_id VARCHAR(64) NOT NULL,
    source VARCHAR(128) NOT NULL,
    payload_sha256 VARCHAR(64) NOT NULL,
    byte_size INTEGER NOT NULL CHECK (byte_size >= 0 AND byte_size <= 1048576),
    received_at BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, receipt_id)
);
