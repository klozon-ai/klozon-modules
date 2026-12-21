/* ---
name: crm_dueQueue
role: reader
maxRows: 500
capability: crmLocal
params:
  - {name: day, type: int, required: true}
--- */
SELECT id,owner,stage,version,next_day FROM m_crm__leads WHERE site=:site AND consent=TRUE AND stage<>'won' AND stage<>'lost' AND next_day<=:day ORDER BY next_day,id
