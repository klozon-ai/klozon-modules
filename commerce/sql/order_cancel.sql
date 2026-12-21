UPDATE m_commerce__orders SET status = 'cancelled', version = version + 1 WHERE site = :site AND order_no = :orderNo AND subject = :subject AND status = 'pending' AND version = :version
