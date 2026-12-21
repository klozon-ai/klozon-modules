/* ---
name: revenue_sources
role: reader
maxRows: 500
capability: revenue
--- */
SELECT id,currency,watermark,version FROM m_revenue__sources WHERE site=:site ORDER BY id
