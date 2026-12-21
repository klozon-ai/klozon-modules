/* ---
name: analytics_channels
role: reader
maxRows: 500
capability: analytics
params:
  - {name: batch, type: string, required: true}
--- */
SELECT channel, COUNT(*) AS sessions, COUNT(DISTINCT visitor) AS visitors, SUM(views) AS views, SUM(CASE WHEN stage=3 THEN 1 ELSE 0 END) AS converted, SUM(CASE WHEN views=1 AND stage<>3 THEN 1 ELSE 0 END) AS bounced FROM m_analytics__sessions WHERE site=:site AND batch=:batch GROUP BY channel ORDER BY channel
