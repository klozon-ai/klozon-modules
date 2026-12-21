UPDATE m_commerce__orders SET status = 'completed', version = version + 1 WHERE site = :site AND order_no = :orderNo AND status = 'shipped' AND version = :version
