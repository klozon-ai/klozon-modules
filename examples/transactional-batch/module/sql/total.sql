SELECT COUNT(*) AS count, SUM(units) AS units FROM m_batch_sample__records
WHERE site=:site AND batch=:batch
