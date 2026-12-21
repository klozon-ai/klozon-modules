# receipt

Declarative receipt ingestion module replacing the legacy Go `services/receipt` process.
Enforces <= 1 MiB byte size, 64-hex SHA-256 raw payload digest, idempotency (same-key different-params rejected), and single outbox event emission (`receipt.recorded`).
