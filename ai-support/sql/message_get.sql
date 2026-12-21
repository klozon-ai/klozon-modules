SELECT turn_id, session_id, role, status, created_at
FROM m_ai_support__messages
WHERE site = :site AND turn_id = :turnId AND subject = :subject;
