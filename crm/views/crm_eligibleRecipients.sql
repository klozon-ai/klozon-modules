/* ---
name: crm_eligibleRecipients
role: reader
maxRows: 10
capability: crmLocal
params:
  - {name: segment, type: string, required: true}
  - {name: channel, type: string, required: true}
  - {name: day, type: int, required: true}
--- */
SELECT id,version,channel FROM m_crm__leads WHERE site=:site AND consent=TRUE AND suppressed=FALSE AND segment=:segment AND channel=:channel AND last_day<=:day - 14 ORDER BY id
