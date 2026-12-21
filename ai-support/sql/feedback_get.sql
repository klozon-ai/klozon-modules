SELECT feedback_id, session_id, turn_id, rating, created_at
FROM m_ai_support__feedback
WHERE site = :site AND feedback_id = :feedbackId;
