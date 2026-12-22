SELECT COUNT(*) AS count, SUM(unit_price_minor * quantity) AS total FROM m_commerce__order_items WHERE site = :site AND order_no = :orderNo AND subject = :subject AND currency = :currency
