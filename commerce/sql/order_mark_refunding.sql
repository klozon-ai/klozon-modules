UPDATE m_commerce__orders SET status = 'refunding', version = version + 1 WHERE site = :site AND order_no = :orderNo AND status = 'paid' AND version = :order_version
