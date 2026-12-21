UPDATE m_crm__leads SET last_day=:day,version=version+1 WHERE site=:site AND id=:id AND version=:version AND last_day<=:day
