CREATE TABLE m_crm__leads (
 site VARCHAR(128) NOT NULL, id VARCHAR(64) NOT NULL, source VARCHAR(64) NOT NULL, source_id VARCHAR(64) NOT NULL,
 owner VARCHAR(64) NOT NULL, stage VARCHAR(32) NOT NULL, version INTEGER NOT NULL,
 consent BOOLEAN NOT NULL, requested_demo BOOLEAN NOT NULL, requested_quote BOOLEAN NOT NULL, has_timeline BOOLEAN NOT NULL,
 segment VARCHAR(64) NOT NULL, channel VARCHAR(64) NOT NULL, suppressed BOOLEAN NOT NULL,
 next_day BIGINT NOT NULL, last_day BIGINT NOT NULL,
 PRIMARY KEY(site,id), UNIQUE(site,source,source_id),
 CHECK (length(id)>0 AND length(source)>0 AND length(source_id)>0 AND length(owner)>0)
) DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
