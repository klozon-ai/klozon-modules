CREATE TABLE m_priority_sample__leads (
 site VARCHAR(128) NOT NULL,
 id INTEGER NOT NULL,
 consent BOOLEAN NOT NULL,
 requested_demo BOOLEAN NOT NULL,
 requested_quote BOOLEAN NOT NULL,
 has_timeline BOOLEAN NOT NULL,
 PRIMARY KEY(site,id)
);
