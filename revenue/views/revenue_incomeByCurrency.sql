/* ---
name: revenue_incomeByCurrency
role: reader
capability: revenue
--- */
SELECT currency, CAST(SUM(CASE WHEN kind='capture' THEN amount ELSE 0 END) AS TEXT) AS captured,
 CAST(SUM(CASE WHEN kind='refund' THEN amount ELSE 0 END) AS TEXT) AS refunds,
 CAST(SUM(CASE WHEN kind='fee' THEN amount ELSE 0 END) AS TEXT) AS fees,
 CAST(SUM(CASE WHEN kind='capture' THEN amount ELSE 0-amount END) AS TEXT) AS net,
 COUNT(*) AS entries FROM m_revenue__ledger WHERE site=:site GROUP BY currency ORDER BY currency
