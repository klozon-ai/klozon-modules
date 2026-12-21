UPDATE m_crm__leads SET owner=:owner,next_day=:nextDay,version=version+1 WHERE site=:site AND id=:id AND version=:version AND consent=TRUE
