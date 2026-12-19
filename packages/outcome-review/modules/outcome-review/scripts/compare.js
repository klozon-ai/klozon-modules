function run({params: p}) {
  const {baseline, current, target, direction, stopLoss, minimumSamples, beforeCount, afterCount} = p;
  if (!["increase","decrease"].includes(direction) || stopLoss <= 0 || minimumSamples < 1 ||
      beforeCount < 0 || afterCount < 0 || !p.evidence.trim()) throw Error("Invalid comparison policy");
  const delta = current - baseline;
  const movement = direction === "increase" ? delta : -delta;
  const reached = direction === "increase" ? current >= target : current <= target;
  const sufficient = Math.min(beforeCount, afterCount) >= minimumSamples;
  const decision = !sufficient ? "collect" : movement <= -stopLoss ? "stop" :
    reached ? "maintain" : "propose";
  return {baseline,current,target,delta,decision,evidence:p.evidence,
    approvalRequired:true, next: {
      collect:"Gather another complete observation window",
      stop:"Request a pause and reconcile external effects",
      maintain:"Verify the result in the next window",
      propose:"Submit one reversible intervention for review"
    }[decision]};
}
