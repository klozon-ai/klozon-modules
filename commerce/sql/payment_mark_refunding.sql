UPDATE m_commerce__payments SET status = 'refunding', version = version + 1 WHERE site = :site AND payment_id = :paymentId AND order_no = :orderNo AND status = 'paid' AND version = :payment_version
