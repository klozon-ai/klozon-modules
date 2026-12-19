function run({ params: { records, day } }) {
  const seen = new Set(), due = [], counts = { new: 0, qualified: 0, proposal: 0, won: 0, lost: 0 };
  if (day < 0) throw new Error("Invalid day");
  for (const row of records) {
    if (!row.id.trim() || !row.owner.trim() || row.version < 0 || row.nextDay < 0 ||
        row.updatedDay < 0 || row.updatedDay > day || seen.has(row.id) || !Object.hasOwn(counts, row.stage))
      throw new Error("Invalid or duplicate record");
    seen.add(row.id);
    counts[row.stage]++;
    if (row.consent && !["won", "lost"].includes(row.stage) && row.nextDay <= day)
      due.push({ id: row.id, owner: row.owner, stage: row.stage, overdueDays: day - row.nextDay });
  }
  return { counts, due: due.sort((a, b) => b.overdueDays - a.overdueDays) };
}
