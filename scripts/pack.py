"""Build and verify the static module catalog in an isolated workspace."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import sys

ROOT = Path(__file__).resolve().parents[1]
ENV = {k: v for k, v in os.environ.items() if not k.startswith(("KLZ_", "KLOZON_"))}



def verify_agent(binary, site, run):
    grants = {
        "analytics": "report", "seo-audit": "audit", "cmo": "plan", "crm": "queue",
        "outreach": "prepare", "funnel-review": "analyze", "revenue": "report"
    }

    def register(name, permissions):
        agent = run(site, "agent", "register", "--name", name, "--role", "reader",
                    "--sites", "consumer", "--types", "page", "--ttl", "10m", "--emit-token")
        for permission in permissions:
            run(site, "agent", "grant", "--name", name, "--perm", permission)
        return dict(ENV, KLZ_TOKEN=agent["token"]["token"], KLZ_AGENT=name)

    def fixture(module, case):
        return json.loads((ROOT / module / "tests" / (case + ".json")).read_text())

    env = register("reporter", [name + ":" + action for name, action in grants.items()
                                if name not in ("seo-audit", "funnel-review")] + ["funnel:analyze"])
    with subprocess.Popen([binary, "mcp", "serve", "--dir", site, "--tools", "module_run"],
                          cwd=site.parent, env=env, text=True, stdin=subprocess.PIPE,
                          stdout=subprocess.PIPE, stderr=subprocess.PIPE) as host:
        def rpc(method, params):
            host.stdin.write(json.dumps(dict(jsonrpc="2.0", id=1, method=method, params=params)) + "\n")
            host.stdin.flush()
            return json.loads(host.stdout.readline())["result"]

        rpc("initialize", {"protocolVersion": "2025-03-26", "clientInfo": {"name": "fixture", "version": "1"}})
        def invoke(module, params, reject=False):
            args = dict(action=module + "." + grants[module], params=params)
            response = rpc("tools/call", {"name": "module_run", "arguments": args})
            assert bool(response.get("isError")) == reject, module
            if not reject:
                envelope = json.loads(response["content"][0]["text"])
                assert "confirm_token" not in envelope
                return envelope["data"]["output"]

        assert invoke("seo-audit", {})["sampled"] > 0
        for module, case in [("analytics", "channels"), ("crm", "follow"), ("cmo", "budget"),
                             ("outreach", "eligible"), ("funnel-review", "sample"), ("revenue", "mixed")]:
            item = fixture(module, case)
            assert invoke(module, item["params"]) == item["expected"], module
        for module, case, key in [("analytics", "channels", "sessions"), ("crm", "follow", "records"),
                                  ("outreach", "eligible", "candidates"), ("revenue", "mixed", "transactions")]:
            params = fixture(module, case)["params"]
            params[key].append(params[key][0])
            invoke(module, params, reject=True)
        host.stdin.close()
        assert host.wait(timeout=10) == 0

    def as_worker(*args, identity):
        p = subprocess.run([binary, *args, "--format", "json"], cwd=site, env=identity,
                               text=True, capture_output=True)
        assert p.returncode == 0, args[:2]
        return json.loads(p.stdout)["data"]

    # Exercise each writeback up to the independent decision; never send a request.
    reviewer = register("independent-reviewer", ["workflow:approve"])
    for module, action, case, workflow, connector in [
            ("outreach", "prepare", "eligible", "outreach-review", "delivery"),
            ("crm", "update", "advance", "crm-sync", "records")]:
        env = register(module + "-worker", ["workflow:read", "workflow:run", module + ":" + action,
                                          "connector:" + connector + ":call"])
        key = "KLZ_CONNECTOR_" + connector.upper()
        env[key + "_URL"] = "https://example.invalid/" + ("approved-outreach" if module == "outreach" else "compare-and-save")
        env[key + "_TOKEN"] = "synthetic-binding"
        item = fixture(module, case)
        flags = []
        for key, value in item["params"].items():
            if key in ("limit", "cooldown"):
                continue
            flags.extend(["-p", key + "=" + (value if isinstance(value, str) else json.dumps(value))])
        assert as_worker("workflow", "check", workflow, identity=env)[0]["ready"]
        job = as_worker("workflow", "run", workflow, "--key", "test", *flags, identity=env)["id"]
        assert as_worker("runs", "work", "--once", identity=env)[job] == "queued"
        assert as_worker("runs", "work", "--once", identity=env)[job] == "approval"
        proposal, = as_worker("approval", "list", identity=reviewer)
        assert proposal["id"] == job
        outbound = proposal["proposal"]["params"]
        if module == "outreach":
            assert outbound["recipients"] == ["p1"] and "candidates" not in outbound
        else:
            assert outbound["record"] == item["expected"]
        as_worker("approval", "reject", job, "--confirm", proposal["approval"], identity=reviewer)
        assert as_worker("runs", "show", job, identity=env)["phase"] == "rejected"
    coordinator = register("coordinator", ["workflow:read", "workflow:run"])
    members = {name: register(name, ["workflow:task"]) for name in ("editor", "verifier", "writer")}
    plan, = as_worker("workflow", "check", "team-review", identity=coordinator)
    assert plan["ready"] and plan["delegations"][0]["agents"] == ["editor", "verifier"]
    job = as_worker("workflow", "run", "team-review", "--key", "team", "-p", "brief=sample",
                    "-p", "source=ref", identity=coordinator)["id"]
    def approve(stage):
        row, = as_worker("approval", "list", identity=reviewer)
        assert row["id"] == job and row["proposal"]["stage"] == stage
        as_worker("approval", "approve", job, "--confirm", row["approval"], identity=reviewer)

    for batch in ({"editor": "draft", "verifier": {"finding": "verified"}}, {"writer": "summary"}):
        assert as_worker("runs", "work", "--once", identity=coordinator)[job] == "approval"
        approve("dispatch")
        assert as_worker("runs", "work", "--once", identity=coordinator)[job] == "task"
        for name, value in batch.items():
            lease = as_worker("runs", "claim", job, identity=members[name])
            expected = {"editor": {"brief": "sample"}, "verifier": {"source": "ref"},
                        "writer": {"copy": "draft", "evidence": "verified"}}
            assert lease["input"] == expected[name]
            answer = site / "response.json"
            answer.write_text(json.dumps(value))
            as_worker("runs", "complete", job, "--claim", lease["claim"], "--file", answer,
                      identity=members[name])
        approve("acceptance")
    assert as_worker("runs", "show", job, identity=coordinator)["phase"] == "done"
    for detailed, recipient, selected, skipped in (
            ("true", "verifier", "detailedReview", "quickReview"),
            ("false", "editor", "quickReview", "detailedReview")):
        args = ["workflow", "run", "review-routing", "--key", detailed,
                "-p", "brief=example", "-p", "detailed=" + detailed]
        preview = as_worker(*args, "--dry-run", identity=coordinator)
        assert preview["decisions"] == {selected: "run", skipped: "skip"}
        assert preview["plannedUnits"] == 1
        job = as_worker(*args, "--confirm", preview["digest"], identity=coordinator)["id"]
        if detailed == "false":
            assert as_worker("runs", "work", "--once", identity=coordinator)[job] == "queued"
        assert as_worker("runs", "work", "--once", identity=coordinator)[job] == "approval"
        approve("dispatch")
        assert as_worker("runs", "work", "--once", identity=coordinator)[job] == "task"
        lease = as_worker("runs", "claim", job, identity=members[recipient])
        answer.write_text(json.dumps("reviewed"))
        as_worker("runs", "complete", job, "--claim", lease["claim"], "--file", answer,
                  identity=members[recipient])
        approve("acceptance")
        if detailed == "true":
            assert as_worker("runs", "work", "--once", identity=coordinator)[job] == "done"
        result = as_worker("runs", "show", job, identity=coordinator)
        assert result["outputs"] == {selected: "reviewed"} and result["skipped"] == {skipped: True}
        assert result["phase"] == "done" and result["used"] == 1
    print("Both conditional paths verified with independent review")
    print("Parallel team review and scoped handoff verified")
    print("Seven domains verified via scoped MCP. Both external proposals rejected before delivery.")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--klz", default="klz")
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    cli = shutil.which(args.klz)
    if not cli:
        parser.error("provide --klz /path/to/klz")
    binary = Path(cli).resolve()
    subprocess.run([sys.executable, ROOT / "scripts/reconcile_commerce.py", "--self-test"], check=True)
    subprocess.run([sys.executable, ROOT / "scripts/check_zero_go.py"], check=True)
    from check_templates import verify
    verify(binary)
    from check_official import verify as verify_official
    from check_outcome import verify as verify_outcome
    verify_official(binary)
    verify_outcome(binary)

    with tempfile.TemporaryDirectory() as tmp:
        tmp = Path(tmp)
        dist = tmp / "dist"
        dist.mkdir()

        def run(site, *cmd):
            result = subprocess.run([binary, *cmd, "--format", "json"], cwd=site,
                                    env=ENV, text=True, capture_output=True)
            data = json.loads(result.stdout)
            if result.returncode or not data["ok"]:
                raise RuntimeError(cmd, data.get("error"))
            return data["data"]

        for name in ("author", "consumer"):
            run(tmp, "new", name, "--headless", "--git=false")
        author, consumer = tmp / "author", tmp / "consumer"
        sources = {}
        for pattern in ("*/module.yaml",):
            for manifest in ROOT.glob(pattern):
                name = manifest.parent.name
                if name in sources:
                    raise RuntimeError(f"duplicate module {name}")
                sources[name] = manifest.parent
        required = {"identity", "commerce", "receipt", "ai-support"}
        missing = required.difference(sources)
        if missing or "support" in sources:
            raise RuntimeError(f"invalid official catalog: missing={sorted(missing)}, retired support={'support' in sources}")
        names = sorted(sources)
        # Only supply missing schema samples to the two disposable test sites.
        # Publishing or installing a source package never adopts them.
        for source in sources.values():
            for sample in sorted((source / "schemas").glob("*.yaml")):
                for site in (author, consumer):
                    target_schema = site / "schemas" / sample.name
                    if not target_schema.exists():
                        shutil.copyfile(sample, target_schema)
        for name in names:
            run(author, "add", sources[name])
            # Changed packages receive new immutable artifact names. Keep legacy URLs.
            version=run(author,"module","inspect",name)["module"]["version"]
            historical=[entry for index in (ROOT/"legacy/catalogs").glob("*/modules.json")
                        for entry in json.loads(index.read_text())["modules"]
                        if entry["name"]==name and entry["version"]==version]
            filename=historical[0]["file"] if historical else f"{name}-{version}.tgz"
            run(author, "module", "pack", name, "--test", "--out", dist / filename)
            if historical and not all(entry["integrity"]=="sha256:"+hashlib.sha256((dist/filename).read_bytes()).hexdigest() for entry in historical):
                raise RuntimeError("module version reused with different source: "+name)
        shutil.copyfile(ROOT/"catalog-transitions.json",dist/"transitions.json")
        pin = run(author, "module", "index", dist)["catalogIntegrity"]
        flags = ["--registry", dist, "--catalog-integrity", pin]
        results = run(consumer, "module", "search", *flags)
        if sorted(x["entry"]["name"] for x in results["matches"] if x["compatible"]) != names:
            raise RuntimeError("headless compatibility check failed")
        for name in names:
            run(consumer, "add", name, *flags)
        # Only the temporary catalog consumer applies migrations. Installation never does.
        for name in names:
            plan = run(consumer, "module", "migrate", name, "--dry-run")
            if plan.get("pending"):
                run(consumer, "module", "migrate", name, "--confirm", plan["digest"])
        passed = run(consumer, "module", "test")
        # The assistant workflow needs both tools explicitly selected by the site.
        actions = run(consumer, "module", "inspect", "crm")["installation"]["routes"]
        selection = {"schemaVersion": 1, "engine": ">=1.1.2",
                     "moduleActions": [actions[key]["selection"] for key in ("get", "leadPriority")]}
        (consumer / "routes").mkdir(exist_ok=True)
        (consumer / "routes/modules.yaml").write_text(json.dumps(selection))
        for category in ("connectors","workflows","prompts"):
            shutil.copytree(ROOT/"examples"/category, consumer/category, dirs_exist_ok=True)
        # Original anonymous-candidate workflow stays available as a locked compatibility fixture.
        shutil.copyfile(ROOT/"examples/legacy/workflows/outreach-review.yaml",consumer/"workflows/outreach-review.yaml")
        assert len(run(consumer,"workflow","list")) >= 3
        baseline = run(consumer, "change", "plan", "--gate")
        assert baseline["gatePassed"] and baseline["actions"]
        candidate = consumer / "changes" / "adapt"
        shutil.copytree(consumer / "schemas", candidate / "schemas")
        page = candidate / "schemas" / "page.yaml"
        page.write_text(page.read_text().replace("\nfields:\n", "\nfields:\n  extra: {type: string, required: true}\n", 1))
        report = run(consumer, "change", "plan", "adapt")
        affected = {row["action"]: row for row in report["actions"]}
        assert "page.extra" in str(affected["page-review.propose"]["issues"])
        assert any(row["name"] == "review-cycle" and row["state"] == "blocked" for row in report["workflows"])
        assert run(consumer, "change", "plan", "--gate") == baseline
        print("Catalog impact and source isolation verified")
        assert not run(consumer,"schedule","list")
        run(consumer, "check")
        assert run(consumer, "run", "seo-audit.audit")["output"]["sampled"] > 0
        result = run(consumer, "run", "lead-triage.assess", "-p", "consent=false",
                     "-p", "requestedDemo=true", "-p", "requestedQuote=true", "-p", "hasTimeline=true")
        assert result["output"]["priority"] == "hold"
        stages = [{"name": "visit", "count": 10}, {"name": "join", "count": 2}]
        result = run(consumer, "run", "funnel-review.analyze", "-p", "stages=" + json.dumps(stages))
        assert result["output"]["conversion"] == 0.2
        reader = run(consumer, "agent", "register", "--name", "catalog-reader", "--role", "reader",
                     "--sites", "consumer", "--types", "page", "--ttl", "5m", "--emit-token")
        check = subprocess.run([binary, "run", "funnel-review.analyze", "-p", "stages=" + json.dumps(stages),
                                "--format", "json"], cwd=consumer, capture_output=True, text=True,
                               env=dict(ENV, KLZ_TOKEN=reader["token"]["token"], KLZ_AGENT="catalog-reader"))
        assert check.returncode and "forbidden" in check.stdout.lower(), "expected scoped denial"
        verify_agent(binary, consumer, run)
        sums = "".join(f"{hashlib.sha256(f.read_bytes()).hexdigest()}  dist/{f.name}\n"
                       for f in sorted(dist.iterdir()))
        (dist / "SHA256SUMS").write_text(sums)
        target = ROOT / "dist"
        target.mkdir(exist_ok=True)
        for f in sorted(dist.iterdir()):
            dest = target / f.name
            if args.check:
                if dest.read_bytes() != f.read_bytes():
                    raise RuntimeError(f"outdated {dest}")
            else:
                shutil.copyfile(f, dest)
        historical={f.name for f in (ROOT/"legacy/catalogs").glob("*/*.tgz")}
        extras=set(f.name for f in target.glob("*.tgz"))-set(f.name for f in dist.glob("*.tgz"))
        if not extras <= historical:
            raise RuntimeError("untracked historical archive")
        for name in extras:
            raw=(target/name).read_bytes()
            if not any(p.read_bytes()==raw for p in (ROOT/"legacy/catalogs").glob("*/"+name)):
                raise RuntimeError("historical artifact changed: "+name)
        print(len(names), "modules,", sum(len(m["passed"]) for m in passed), "fixtures,", pin)
        from check_legacy import verify as verify_legacy
        verify_legacy(binary)


if __name__ == "__main__":
    main()
