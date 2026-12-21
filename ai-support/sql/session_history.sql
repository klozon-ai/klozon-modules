SELECT turn_id, role, status, created_at FROM m_ai_support__messages WHERE site = :site AND session_id = :sessionId AND subject = :subject
