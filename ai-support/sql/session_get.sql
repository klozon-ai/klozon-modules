SELECT session_id, subject, lang, expires_at, created_at
FROM m_ai_support__sessions
WHERE site = :site AND session_id = :sessionId AND subject = :subject;
