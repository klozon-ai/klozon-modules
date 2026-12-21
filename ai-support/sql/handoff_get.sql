SELECT handoff_id, session_id, subject, status, created_at
FROM m_ai_support__handoffs
WHERE site = :site AND handoff_id = :handoffId AND subject = :subject;
