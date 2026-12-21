CREATE TABLE m_batch_sample__records (
  site VARCHAR(128) NOT NULL,
  batch VARCHAR(64) NOT NULL,
  source VARCHAR(64) NOT NULL,
  units BIGINT NOT NULL,
  version INTEGER NOT NULL,
  PRIMARY KEY (site, batch, source)
);
