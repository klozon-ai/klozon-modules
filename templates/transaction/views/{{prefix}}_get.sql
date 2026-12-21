/* ---
name: {{prefix}}_get
role: reader
params:
  - {name: value, type: string, required: true}
--- */
SELECT id,version FROM m_{{prefix}}__records WHERE site=:site AND id=:value
