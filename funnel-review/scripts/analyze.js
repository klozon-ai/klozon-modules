function run({ params: { stages } }) {
  if (stages.length < 2) throw new Error("Expected at least two stages");
  const names = new Set();
  const steps = [];
  for (let i = 0; i < stages.length; i++) {
    const { name, count } = stages[i];
    if (!name.trim() || names.has(name.trim()) || count < 0) throw new Error("Invalid stage");
    names.add(name.trim());
    if (i === 0) continue;
    const previous = stages[i - 1];
    if (count > previous.count) throw new Error("Stage count increased");
    const step = { from: previous.name, to: name, lost: previous.count - count };
    if (previous.count) step.conversion = count / previous.count;
    steps.push(step);
  }
  const result = { measurable: stages[0].count > 0, steps };
  if (result.measurable) result.conversion = stages[stages.length - 1].count / stages[0].count;
  return result;
}
