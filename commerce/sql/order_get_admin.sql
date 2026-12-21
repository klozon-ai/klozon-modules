SELECT order_no, status, currency, total_minor, recipient, address, phone, carrier, tracking_no, created_at, version FROM m_commerce__orders WHERE site = :site AND order_no = :orderNo
