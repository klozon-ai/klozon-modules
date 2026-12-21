UPDATE m_identity__sessions SET status = 'revoked', version = version + 1 WHERE site = :site AND session_ref = :sessionRef AND status = 'active' AND version = :version
