function run({ params }) {
  if (!params.consent) return { priority: "hold", signals: ["no-consent"] };
  const signals = [];
  if (params.requestedQuote) signals.push("quote");
  if (params.requestedDemo) signals.push("demo");
  if (params.hasTimeline) signals.push("timeline");
  const intent = params.requestedQuote || params.requestedDemo;
  const priority = intent && params.hasTimeline ? "high" : intent ? "normal" : "low";
  return { priority, signals };
}
