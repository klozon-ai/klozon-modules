SELECT session_ref, member_id, provider, auth_cap_version, provider_cap_version, status, expires_at, version FROM m_identity__sessions WHERE site = :site AND session_ref = :sessionRef
