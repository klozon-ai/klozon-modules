function run({ rows, params }) {
  const maxTitle = params.maxTitle ?? 60;
  const maxDescription = params.maxDescription ?? 160;
  if (maxTitle < 1 || maxDescription < 1) throw new Error("Expected positive limits");
  const pages = rows.map(row => ({
    slug: row.slug,
    title: row.seoTitle?.trim() || row.title?.trim() || "",
    description: row.seoDescription?.trim() || row.summary?.trim() || ""
  }));
  const findings = [];
  for (const page of pages) {
    const issues = [];
    for (const [key, limit] of [["title", maxTitle], ["description", maxDescription]]) {
      const value = page[key];
      if (!value) { issues.push("missing-" + key); continue; }
      if (Array.from(value).length > limit) issues.push("long-" + key);
      if (pages.some(other => other !== page && other[key].toLowerCase() === value.toLowerCase()))
        issues.push("duplicate-" + key);
    }
    if (issues.length) findings.push({ slug: page.slug, issues });
  }
  return { sampled: pages.length, findings };
}
