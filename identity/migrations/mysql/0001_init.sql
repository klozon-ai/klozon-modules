CREATE TABLE m_identity__members (
    site VARCHAR(128) NOT NULL,
    member_id VARCHAR(64) NOT NULL,
    status VARCHAR(32) NOT NULL,
    display_name VARCHAR(128) NOT NULL,
    created_at BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, member_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE m_identity__identities (
    site VARCHAR(128) NOT NULL,
    provider VARCHAR(32) NOT NULL,
    namespace VARCHAR(128) NOT NULL,
    subject_key VARCHAR(128) NOT NULL,
    member_id VARCHAR(64) NOT NULL,
    masked_label VARCHAR(128) NOT NULL,
    created_at BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, provider, namespace, subject_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE m_identity__sessions (
    site VARCHAR(128) NOT NULL,
    session_ref VARCHAR(128) NOT NULL,
    member_id VARCHAR(64) NOT NULL,
    provider VARCHAR(32) NOT NULL,
    auth_cap_version INTEGER NOT NULL,
    provider_cap_version INTEGER NOT NULL,
    status VARCHAR(32) NOT NULL,
    expires_at BIGINT NOT NULL,
    created_at BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, session_ref)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
