CREATE TABLE m_ai_support__sessions (
    site VARCHAR(128) NOT NULL,
    session_id VARCHAR(64) NOT NULL,
    subject VARCHAR(128) NOT NULL,
    lang VARCHAR(16) NOT NULL,
    expires_at BIGINT NOT NULL,
    created_at BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, session_id)
);

CREATE TABLE m_ai_support__messages (
    site VARCHAR(128) NOT NULL,
    turn_id VARCHAR(64) NOT NULL,
    session_id VARCHAR(64) NOT NULL,
    subject VARCHAR(128) NOT NULL,
    role VARCHAR(16) NOT NULL,
    content TEXT NOT NULL,
    status VARCHAR(16) NOT NULL,
    created_at BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, turn_id)
);

CREATE TABLE m_ai_support__feedback (
    site VARCHAR(128) NOT NULL,
    feedback_id VARCHAR(64) NOT NULL,
    session_id VARCHAR(64) NOT NULL,
    turn_id VARCHAR(64) NOT NULL,
    rating INTEGER NOT NULL,
    created_at BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, feedback_id)
);

CREATE TABLE m_ai_support__leads (
    site VARCHAR(128) NOT NULL,
    lead_id VARCHAR(64) NOT NULL,
    session_id VARCHAR(64) NOT NULL,
    email VARCHAR(256) NOT NULL,
    topic VARCHAR(128) NOT NULL,
    consent INTEGER NOT NULL,
    created_at BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, lead_id)
);

CREATE TABLE m_ai_support__handoffs (
    site VARCHAR(128) NOT NULL,
    handoff_id VARCHAR(64) NOT NULL,
    session_id VARCHAR(64) NOT NULL,
    subject VARCHAR(128) NOT NULL,
    reason VARCHAR(256) NOT NULL,
    status VARCHAR(32) NOT NULL,
    created_at BIGINT NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, handoff_id)
);
