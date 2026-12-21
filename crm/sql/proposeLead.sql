UPDATE m_crm__leads SET stage='proposal',version=version+1 WHERE site=:site AND id=:id AND version=:version AND stage='qualified'
