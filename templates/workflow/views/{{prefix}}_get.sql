/* ---
name: {{prefix}}_get
role: reader
params:
  - {name: value, type: string, required: true}
--- */
SELECT :value AS value
