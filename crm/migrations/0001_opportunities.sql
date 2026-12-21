CREATE TABLE m_crm__opportunities (
    site VARCHAR(128) NOT NULL,
    id VARCHAR(64) NOT NULL,
    owner VARCHAR(128) NOT NULL,
    stage VARCHAR(32) NOT NULL,
    version INTEGER NOT NULL,
    PRIMARY KEY (site, id)
);
