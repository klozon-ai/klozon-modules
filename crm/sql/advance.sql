UPDATE m_crm__opportunities SET stage='qualified', version=version+1 WHERE site=:site AND id=:recordId AND stage='new' AND version=:version;
