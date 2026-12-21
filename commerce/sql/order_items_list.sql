SELECT product_slug, title, unit_price_minor, currency, quantity, line_total_minor FROM m_commerce__order_items WHERE site = :site AND order_no = :orderNo AND subject = :subject
