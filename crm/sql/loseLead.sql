UPDATE m_crm__leads SET stage='lost',version=version+1 WHERE site=:site AND id=:id AND version=:version AND stage=:stage
