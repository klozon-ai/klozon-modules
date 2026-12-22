SELECT refund_id, payment_id, order_no, amount_minor, status, version FROM m_commerce__refunds WHERE site = :site AND refund_id = :refundId
