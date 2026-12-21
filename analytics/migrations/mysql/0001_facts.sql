CREATE TABLE m_analytics__batches (
 site VARCHAR(128) NOT NULL,id VARCHAR(64) NOT NULL,source VARCHAR(64) NOT NULL,version INTEGER NOT NULL,
 PRIMARY KEY(site,id), CHECK(length(id)>0 AND length(source)>0)
) DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
CREATE TABLE m_analytics__sessions (
 site VARCHAR(128) NOT NULL,batch VARCHAR(64) NOT NULL,id VARCHAR(64) NOT NULL,visitor VARCHAR(64) NOT NULL,channel VARCHAR(64) NOT NULL,
 stage INTEGER NOT NULL,views BIGINT NOT NULL,version INTEGER NOT NULL, PRIMARY KEY(site,batch,id),
 CHECK(stage>=1 AND stage<=3 AND views>=1 AND views<=1000000000 AND length(visitor)>0 AND length(channel)>0)
) DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
CREATE TABLE m_analytics__events (
 site VARCHAR(128) NOT NULL,batch VARCHAR(64) NOT NULL,id VARCHAR(64) NOT NULL,session_id VARCHAR(64) NOT NULL,kind VARCHAR(32) NOT NULL,version INTEGER NOT NULL,
 PRIMARY KEY(site,batch,id)
) DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
