"""Prepare a reproducible review under an observer identity. Never enqueue here."""
import argparse
import datetime as dt
import hashlib
import json
import os
from pathlib import Path
import subprocess

parser = argparse.ArgumentParser()
parser.add_argument("--klz",default="klz")
parser.add_argument("--until",required=True,help="exclusive UTC date YYYY-MM-DD")
parser.add_argument("--out",type=Path,required=True)
args = parser.parse_args()
if not os.getenv("KLZ_AGENT") or not os.getenv("KLZ_TOKEN"):
    raise SystemExit("use a dedicated observer")
policy = json.loads(Path(__file__).with_name("goal.json").read_text())
end = dt.date.fromisoformat(args.until)
if end > dt.datetime.now(dt.timezone.utc).date() or not 1 <= policy["windowDays"] <= 366:
    raise SystemExit("choose complete historical UTC windows")
interval = dt.timedelta(days=policy["windowDays"])
if policy["aggregation"] not in ("mean","sum","min","max") or policy["allowedActions"] != ["propose"]:
    raise SystemExit("review policy requires human attention")

def summarize(start, stop):
    selector = [args.klz,"runs","metrics","--summary","--workflow",policy["workflow"],
                "--metric",policy["metric"],"--since",str(start)+"T00:00:00Z",
                "--until",str(stop)+"T00:00:00Z","--limit","100","--format","json"]
    rows = json.loads(subprocess.check_output(selector))["data"]
    matches = [row for row in rows if row["unit"] == policy["unit"] and row.get("step","") == policy["step"]]
    if len(rows) >= 100 or len(matches) != 1:
        raise SystemExit("missing, truncated or mixed evidence; no decision")
    return matches[0]

before = summarize(end-2*interval,end-interval)
after = summarize(end-interval,end)
if before["digest"] != after["digest"]:
    raise SystemExit("workflow contracts differ; reconcile evidence")
report = {"policy":policy,"before":before,"after":after,"until":str(end),
          "since":str(end-2*interval),"split":str(end-interval),"nextReview":str(end+interval)}
key = hashlib.sha256(json.dumps(report,sort_keys=True).encode()).hexdigest()
params = {k:policy[k] for k in ("target","direction","minimumSamples","stopLoss")}
params.update(evidence=key,baseline=before[policy["aggregation"]],current=after[policy["aggregation"]],
              beforeCount=before["count"],afterCount=after["count"])
report.update(params=params,key=key)
with args.out.open("x") as f:
    json.dump(report,f,indent=2)
print(json.dumps({"key":key,"nextReview":report["nextReview"]}))
