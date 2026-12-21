/* ---
name: analytics_overview
role: reader
capability: analytics
params:
  - {name: batch, type: string, required: true}
--- */
SELECT b.id, COUNT(s.id) AS sessions, COUNT(DISTINCT s.visitor) AS visitors,
 SUM(CASE WHEN s.id IS NULL THEN 0 ELSE s.views END) AS views,
 COUNT(CASE WHEN s.stage=3 THEN 1 END) AS converted,
 COUNT(CASE WHEN s.views=1 AND s.stage<>3 THEN 1 END) AS bounced
FROM m_analytics__batches AS b LEFT JOIN m_analytics__sessions AS s ON b.site=s.site AND b.id=s.batch
WHERE b.site=:site AND b.id=:batch GROUP BY b.id
