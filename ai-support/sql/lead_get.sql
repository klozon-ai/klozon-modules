SELECT lead_id, session_id, topic, consent, created_at
FROM m_ai_support__leads
WHERE site = :site AND lead_id = :leadId;
