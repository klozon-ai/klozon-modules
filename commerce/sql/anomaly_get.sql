SELECT anomaly_id, order_no, payment_id, reason, created_at, version FROM m_commerce__payment_anomalies WHERE site = :site AND anomaly_id = :anomalyId
