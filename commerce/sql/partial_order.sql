UPDATE m_commerce__orders SET status = 'paid', version = version + 1 WHERE site = :site AND order_no = :orderNo AND status = 'refunding' AND version = :order_version
