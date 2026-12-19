function run({ params: { record, stage, owner, nextDay, consent, day } }) {
  const transitions = {
    new: ["qualified", "lost"], qualified: ["proposal", "lost"],
    proposal: ["won", "lost"], won: [], lost: []
  };
  if (!record.id.trim() || !owner.trim() || record.version < 0 ||
      !Number.isSafeInteger(record.version + 1) || !Object.hasOwn(transitions, record.stage) ||
      (stage !== record.stage && !transitions[record.stage].includes(stage)))
    throw new Error("Invalid record or lifecycle transition");
  const closed = stage === "won" || stage === "lost";
  if (day < 0 || day < record.updatedDay || nextDay < 0 || (!closed && consent && nextDay < day))
    throw new Error("Invalid follow-up day");
  return { id: record.id, owner, stage, version: record.version + 1,
    updatedDay: day, nextDay: closed || !consent ? 0 : nextDay, consent };
}
