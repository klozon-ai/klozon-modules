SELECT order_no, currency, total_minor FROM m_commerce__orders WHERE site = :site AND order_no = :orderNo AND subject = :subject AND status = 'pending'
