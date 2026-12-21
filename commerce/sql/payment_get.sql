SELECT payment_id, order_no, provider, provider_trade_no, currency, amount_minor, status, created_at, version FROM m_commerce__payments WHERE site = :site AND payment_id = :paymentId
