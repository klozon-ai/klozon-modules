DELETE FROM m_ai_support__sessions WHERE site = :site AND session_id = :sessionId AND expires_at <= :nowUnix AND version = :version
