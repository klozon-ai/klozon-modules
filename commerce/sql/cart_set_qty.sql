UPDATE m_commerce__cart_items SET quantity = :quantity, version = version + 1 WHERE site = :site AND subject = :subject AND product_slug = :productSlug AND version = :version
