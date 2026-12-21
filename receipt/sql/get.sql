SELECT receipt_id, source, payload_sha256, byte_size, received_at, version FROM m_receipt__records WHERE site = :site AND receipt_id = :receiptId
