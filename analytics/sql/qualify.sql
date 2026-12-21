UPDATE m_analytics__sessions SET stage=2,version=version+1 WHERE site=:site AND batch=:batch AND id=:id AND version=:version AND stage=1
