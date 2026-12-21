CREATE TABLE m_crm__deliveries (
 site VARCHAR(128) NOT NULL, campaign VARCHAR(64) NOT NULL, lead_id VARCHAR(64) NOT NULL,
 receipt VARCHAR(64) NOT NULL, delivered_day BIGINT NOT NULL, version INTEGER NOT NULL,
 PRIMARY KEY(site,campaign,lead_id)
) DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
