CREATE TABLE IF NOT EXISTS svc_receipt_log (
  request_id VARCHAR(64) PRIMARY KEY,
  payload_digest VARCHAR(64) NOT NULL,
  recorded BIGINT NOT NULL
);
