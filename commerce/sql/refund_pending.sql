SELECT refund_id, payment_id, order_no, amount_minor, status, version FROM m_commerce__refunds WHERE site = :site AND payment_id = :paymentId AND status = 'pending'
