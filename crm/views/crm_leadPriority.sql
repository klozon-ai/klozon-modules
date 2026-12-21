/* ---
name: crm_leadPriority
role: reader
maxRows: 500
capability: crmLocal
--- */
SELECT id,
 CASE WHEN NOT consent THEN 'hold'
 WHEN (requested_demo OR requested_quote) AND has_timeline THEN 'high'
 WHEN requested_demo OR requested_quote THEN 'normal'
 ELSE 'low' END AS priority,
 CASE WHEN NOT consent THEN 'no-consent'
 WHEN requested_quote AND requested_demo AND has_timeline THEN 'quote,demo,timeline'
 WHEN requested_quote AND requested_demo THEN 'quote,demo'
 WHEN requested_quote AND has_timeline THEN 'quote,timeline'
 WHEN requested_demo AND has_timeline THEN 'demo,timeline'
 WHEN requested_quote THEN 'quote'
 WHEN requested_demo THEN 'demo'
 WHEN has_timeline THEN 'timeline' ELSE '' END AS signals
FROM m_crm__leads
WHERE site=:site
ORDER BY id
