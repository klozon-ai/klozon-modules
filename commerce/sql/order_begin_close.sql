UPDATE m_commerce__orders SET status = 'closing', version = version + 1 WHERE site = :site AND order_no = :orderNo AND status = 'pending' AND version = :version
