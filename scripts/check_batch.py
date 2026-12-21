"""Run the transactional batch example with a disposable headless workspace."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

binary = Path(sys.argv[1]).resolve()
source = Path(__file__).resolve().parents[1] / "examples" / "transactional-batch"
env = {k: v for k, v in os.environ.items() if not k.startswith(("KLZ_", "KLOZON_"))}


with tempfile.TemporaryDirectory() as temp:
    site = Path(temp)

    def run(*args, reject=False):
        result = subprocess.run([binary, *args, "--format", "json"], cwd=site, env=env,
                                text=True, capture_output=True)
        if reject:
            assert result.returncode, args[:2]
            return
        if result.returncode:
            raise RuntimeError(args[:2], result.stdout[:400])
        return json.loads(result.stdout)["data"]

    run("new", "fixture", "--headless", "--git=false")
    site /= "fixture"
    shutil.copyfile(source / "measurement.yaml", site / "schemas" / "measurement.yaml")
    run("add", source / "module")
    info = run("module", "inspect", "batch-sample")
    plan = run("module", "migrate", "batch-sample", "--dry-run")
    run("module", "migrate", "batch-sample", "--confirm", plan["digest"])
    selection = {"schemaVersion": 1, "engine": ">=1.1.2", "moduleActions":
                 [info["installation"]["routes"]["record"]["selection"]]}
    for name, permission in [("reviewer", "sample:approve"), ("notifier", "sample:notify")]:
        agent = run("agent", "register", "--name", name, "--role", "reader",
                    "--sites", "fixture", "--types", "measurement", "--ttl", "10m", "--emit-token")
        run("agent", "grant", "--name", name, "--perm", permission)
        if name == "reviewer":
            run("agent", "grant", "--name", name, "--perm", "sample:adjust")
            reviewer = agent["token"]["token"]
        else:
            notifier = agent["token"]["token"]
    selection["moduleActions"].extend([info["installation"]["routes"]["adjust"]["selection"],
                                      dict(info["installation"]["routes"]["notify"]["selection"], automaticFor=["notifier"])])
    (site / "routes").mkdir(exist_ok=True)
    (site / "routes" / "modules.yaml").write_text(json.dumps(selection))
    run("route", "check")
    for slug, value in [("first", 1.23), ("second", 2.34)]:
        draft = site / "draft.json"
        draft.write_text(json.dumps({"slug": slug, "title": slug, "value": value}))
        run("content", "create", "--site", "fixture", "--type", "measurement", "--file", draft)
        run("content", "set-status", "--site", "fixture", "--type", "measurement", "--slug", slug, "--to", "published")
    args = ["run", "batch-sample.record", "-p", "batch=one", "-p",
            'items=[{"slug":"first"},{"slug":"second"}]', "--idempotency-key", "one"]
    preview = run(*args, "--dry-run")
    result = run(*args, "--confirm", preview["confirm"])
    assert result == {"count": 2, "units": 357}, result
    assert run(*args, "--confirm", preview["confirm"]) == result
    adjust = ["run", "batch-sample.adjust", "-p", "batch=one", "-p", "source=first",
              "-p", "units=444", "-p", "version=1", "--idempotency-key", "adjust"]
    approval = run(*adjust, "--dry-run")
    run(*adjust, "--confirm", approval["confirm"], reject=True)
    run(*adjust, "--confirm", approval["confirm"], "--approve-digest", approval["approvalDigest"], "--token", reviewer)
    assert run(*adjust, "--confirm", approval["confirm"]) == {"units":444, "version":2}
    notify = ["run", "batch-sample.notify", "-p", "batch=notification", "-p", "source=event", "-p", "units=1", "--idempotency-key", "notify"]
    run(*notify, reject=True)
    run(*notify, "--token", notifier)
    run(*notify, "--token", notifier)
    (site / "schemas" / "measurement.yaml").write_text("type: measurement\nfields:\n  value: {type: string}\n")
    run("route", "check", reject=True)
    run("run", "batch-sample.record", "-p", "batch=two", reject=True)
    print("batch projection, count assertion, replay and schema drift passed")
