UPDATE m_commerce__inventory SET available = :available, version = version + 1 WHERE site = :site AND product_slug = :productSlug AND version = :version
