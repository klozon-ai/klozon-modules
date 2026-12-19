function run({ params, rows }) {
  const maxTitle = params.maxTitle ?? 60;
  if (maxTitle < 1) throw new Error("maxTitle must be positive");
  const findings = [];
  for (const { slug, title, summary } of rows) {
    if (!summary?.trim()) findings.push({ slug, reason: "missing-summary" });
    if (Array.from(title).length > maxTitle) findings.push({ slug, reason: "long-title" });
  }
  return { sampled: rows.length, findings };
}
