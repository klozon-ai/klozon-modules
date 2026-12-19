function run({ params: { campaigns, budget, currency, minimumSessions } }) {
  if (budget < 0 || minimumSessions < 1 || !/^[A-Z]{3}$/.test(currency))
    throw new Error("Use a nonnegative budget, currency and positive sample threshold");
  const seen = new Set();
  const plan = campaigns.map(c => {
    if (!c.id.trim() || seen.has(c.id) || c.sessions < 0 || c.orders < 0 || c.orders > c.sessions ||
        c.spend < 0 || c.revenue < 0 || c.cap < 0) throw new Error("Invalid campaign");
    seen.add(c.id);
    const decision = c.sessions < minimumSessions || !c.spend ? "measure"
      : c.orders && c.revenue > c.spend ? "test" : "review";
    const row = { id: c.id, decision, allocation: 0, cap: c.cap };
    if (c.spend) row.roas = c.revenue / c.spend;
    if (c.sessions) row.conversion = c.orders / c.sessions;
    return row;
  });
  plan.sort((a, b) => (b.roas || 0) - (a.roas || 0));
  let remaining = budget;
  for (const row of plan) {
    if (row.decision === "test") {
      row.allocation = Math.min(remaining, row.cap);
      remaining -= row.allocation;
    }
  }
  return { currency, plan, remaining };
}
