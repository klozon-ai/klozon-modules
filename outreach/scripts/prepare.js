function run({ params: { candidates, segment, campaign, message, day, cooldown, limit, requireRecipients } }) {
  if (cooldown < 1 || day < 0 || limit < 1 || limit > 100 || !segment.trim() ||
      !campaign.trim() || !message.trim()) throw new Error("Invalid campaign settings");
  const selected = [], seen = new Set();
  for (const c of candidates) {
    if (!/^[A-Za-z0-9_-]{1,64}$/.test(c.id) || seen.has(c.id) ||
        (c.lastDay !== undefined && (c.lastDay < 0 || c.lastDay > day)))
      throw new Error("Duplicate or invalid prospect");
    seen.add(c.id);
    if (!c.optIn || c.suppressed || c.segment !== segment ||
        (c.lastDay !== undefined && day - c.lastDay < cooldown)) continue;
    if (selected.length < limit) selected.push(c.id);
  }
  if (requireRecipients && !selected.length) throw new Error("No eligible prospects. Stop without delivery.");
  return { campaign, message, selected, excluded: candidates.length - selected.length };
}
