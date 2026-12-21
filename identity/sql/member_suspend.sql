UPDATE m_identity__members SET status = 'suspended', version = version + 1 WHERE site = :site AND member_id = :memberId AND version = :version
