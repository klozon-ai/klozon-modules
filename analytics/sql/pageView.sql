UPDATE m_analytics__sessions SET views=views+1,version=version+1 WHERE site=:site AND batch=:batch AND id=:id AND version=:version
