UPDATE m_commerce__orders SET status = 'cancelled', version = version + 1 WHERE site = :site AND order_no = :orderNo AND status = 'closing' AND version = :version
