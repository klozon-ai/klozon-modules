/* ---
name: revenue_income
role: reader
maxRows: 500
capability: revenue
params:
  - {name: source, type: string, required: true}
--- */
SELECT s.currency,s.watermark, CAST(SUM(CASE WHEN l.kind='capture' THEN l.amount ELSE 0 END) AS CHAR) AS captured,
 CAST(SUM(CASE WHEN l.kind='refund' THEN l.amount ELSE 0 END) AS CHAR) AS refunds,
 CAST(SUM(CASE WHEN l.kind='fee' THEN l.amount ELSE 0 END) AS CHAR) AS fees,
 CAST(SUM(CASE WHEN l.kind='capture' THEN l.amount WHEN l.kind='refund' OR l.kind='fee' THEN 0-l.amount ELSE 0 END) AS CHAR) AS net,
 COUNT(l.id) AS entries FROM m_revenue__sources AS s LEFT JOIN m_revenue__ledger AS l ON s.site=l.site AND s.id=l.source AND s.currency=l.currency
WHERE s.site=:site AND s.id=:source GROUP BY s.currency,s.watermark
