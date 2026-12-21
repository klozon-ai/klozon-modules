UPDATE m_commerce__orders SET total_minor = :computed_total, version = version + 1 WHERE site = :site AND order_no = :orderNo AND subject = :subject AND version = 1
