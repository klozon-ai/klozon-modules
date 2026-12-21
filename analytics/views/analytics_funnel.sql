/* ---
name: analytics_funnel
role: reader
maxRows: 500
capability: analytics
params:
  - {name: batch, type: string, required: true}
--- */
SELECT b.id, COUNT(s.id) AS started, COUNT(CASE WHEN s.stage>=2 THEN 1 END) AS qualified,
 COUNT(CASE WHEN s.stage=3 THEN 1 END) AS converted,
 CASE WHEN COUNT(s.id)=0 THEN FALSE ELSE TRUE END AS measurable,
 CASE WHEN COUNT(s.id)=0 THEN NULL ELSE SUM(CASE WHEN s.stage=3 THEN 1.0 ELSE 0.0 END)/COUNT(s.id) END AS conversion,
 CASE WHEN COUNT(s.id)=0 THEN NULL ELSE SUM(CASE WHEN s.stage>=2 THEN 1.0 ELSE 0.0 END)/COUNT(s.id) END AS qualification,
 CASE WHEN COUNT(CASE WHEN s.stage>=2 THEN 1 END)=0 THEN NULL ELSE SUM(CASE WHEN s.stage=3 THEN 1.0 ELSE 0.0 END)/COUNT(CASE WHEN s.stage>=2 THEN 1 END) END AS completion
FROM m_analytics__batches AS b LEFT JOIN m_analytics__sessions AS s ON b.site=s.site AND b.id=s.batch
WHERE b.site=:site AND b.id=:batch GROUP BY b.id
