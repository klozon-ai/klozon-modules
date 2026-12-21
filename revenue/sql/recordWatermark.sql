UPDATE m_revenue__sources SET watermark=:watermark,version=version+1 WHERE site=:site AND id=:id AND version=:version AND watermark<=:watermark
