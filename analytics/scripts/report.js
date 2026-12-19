function run({ params: { sessions } }) {
  const seen = new Set(), visitors = new Set(), channels = new Map();
  let views = 0, converted = 0, bounced = 0;
  for (const s of sessions) {
    if (!s.id.trim() || !s.visitor.trim() || !s.channel.trim() || s.views < 1 || seen.has(s.id))
      throw new Error("Expected distinct sessions and positive page views");
    seen.add(s.id);
    visitors.add(s.visitor);
    const channel = s.channel.trim();
    const group = channels.get(channel) || { channel, sessions: 0, converted: 0 };
    group.sessions++;
    group.converted += Number(s.converted);
    channels.set(channel, group);
    converted += Number(s.converted);
    bounced += Number(s.views === 1 && !s.converted);
    views += s.views;
    if (!Number.isSafeInteger(views)) throw new Error("View count out of range");
  }
  const report = { sessions: seen.size, visitors: visitors.size, views, converted, bounced,
    channels: Array.from(channels.values(), row => ({ ...row, rate: row.converted / row.sessions })) };
  if (seen.size) {
    report.conversion = converted / seen.size;
    report.bounce = bounced / seen.size;
  }
  return report;
}
