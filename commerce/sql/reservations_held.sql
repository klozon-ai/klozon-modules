SELECT product_slug, quantity, version FROM m_commerce__stock_reservations WHERE site = :site AND order_no = :orderNo AND subject = :subject AND status = 'held'
