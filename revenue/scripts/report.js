function run({ params: { transactions } }) {
  const seen = new Set(), groups = new Map();
  for (const tx of transactions) {
    if (!tx.id.trim() || seen.has(tx.id) || !/^[A-Z]{3}$/.test(tx.currency) ||
        tx.amount < 0 || !["capture", "refund", "fee"].includes(tx.kind))
      throw new Error("Invalid or duplicate transaction");
    seen.add(tx.id);
    const row = groups.get(tx.currency) || { currency: tx.currency, captured: 0, refunds: 0, fees: 0, payments: 0 };
    if (tx.kind === "capture") { row.captured += tx.amount; row.payments++; }
    if (tx.kind === "fee") row.fees += tx.amount;
    if (tx.kind === "refund") row.refunds += tx.amount;
    row.net = row.captured - row.refunds - row.fees;
    if (![row.captured, row.refunds, row.fees, row.net].every(Number.isSafeInteger))
      throw new Error("Amount exceeds exact minor units");
    groups.set(tx.currency, row);
  }
  return { currencies: [...groups.values()] };
}
