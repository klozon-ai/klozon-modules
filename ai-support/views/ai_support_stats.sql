/* ---
name: ai_support_stats
role: auditor
maxRows: 100
capability: aiSupport
--- */
SELECT status, COUNT(*) AS turn_count
FROM m_ai_support__messages
WHERE site = :site
GROUP BY status
ORDER BY status
