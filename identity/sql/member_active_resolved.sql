SELECT member_id, status FROM m_identity__members WHERE site = :site AND member_id = :resolved_member AND status = 'active'
