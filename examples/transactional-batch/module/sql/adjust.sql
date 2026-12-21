UPDATE m_batch_sample__records SET units=:units,version=version+1
WHERE site=:site AND batch=:batch AND source=:source AND version=:version
