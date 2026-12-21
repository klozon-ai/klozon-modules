/* ---
name: analytics_batchStatus
role: reader
maxRows: 500
capability: analytics
params:
  - {name: batch, type: string, required: true}
--- */
SELECT id,source FROM m_analytics__batches WHERE site=:site AND id=:batch
