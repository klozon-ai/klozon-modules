SELECT session_id, payment_id, order_no, provider, session_ref, expires_at, version FROM m_commerce__payment_sessions WHERE site = :site AND session_id = :sessionId
