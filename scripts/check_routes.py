"""Exercise explicit CRM route adoption on a disposable headless site."""
from concurrent.futures import ThreadPoolExecutor
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

binary = Path(sys.argv[1]).resolve()
source = Path(__file__).resolve().parents[1] / "crm"
env = {k: v for k, v in os.environ.items() if not k.startswith(("KLZ_", "KLOZON_"))}


def run(*args, rejected=None):
    proc = subprocess.run([binary, *args, "--format", "json"], cwd=site, env=env,
                          capture_output=True, text=True)
    if rejected:
        if not proc.returncode or rejected not in proc.stdout + proc.stderr:
            raise RuntimeError(args[:2], rejected, proc.stdout[:220], proc.stderr[:120])
        return
    if proc.returncode:
        raise RuntimeError(args[:2], proc.stdout[:300], proc.stderr[:120])
    return json.loads(proc.stdout)["data"]


with tempfile.TemporaryDirectory() as root:
    site = Path(root)
    run("new", "fixture", "--headless", "--git=false")
    site = site / "fixture"
    run("add", source)
    run("module", "test", "crm")
    info = run("module", "inspect", "crm")["installation"]["routes"]
    assert not any(item["selected"] for item in info.values())
    run("run", "crm.get", "-p", "recordId=r1", rejected="not selected")
    (site / "routes").mkdir(exist_ok=True)
    selection = {"schemaVersion": 1, "engine": ">=1.1.2",
                 "moduleActions": [item["selection"] for item in info.values()]}
    (site / "routes/modules.yaml").write_text(json.dumps(selection))
    run("route", "check", rejected="pending migrations")
    digest = run("module", "migrate", "crm", "--dry-run")["digest"]
    run("module", "migrate", "crm", "--confirm", digest)
    run("route", "check")
    create = ["run", "crm.create", "-p", "recordId=r1", "-p", "owner=demo", "--idempotency-key", "create1"]
    run(*create, "--dry-run", rejected="FEATURE_DISABLED")
    run("site", "enable-capability", "--site", "fixture", "--feature", "crm")
    review = run(*create, "--dry-run")
    run(*create, rejected="REVIEW_REQUIRED")
    assert run(*create, "--confirm", review["confirm"])["stage"] == "new"
    assert run("run", "crm.get", "-p", "recordId=r1")["version"] == 1
    advance = ["run", "crm.advance", "-p", "recordId=r1", "-p", "version=1", "--idempotency-key", "advance1"]
    proof = run(*advance, "--dry-run")["confirm"]
    result = run("route", "run", "crmAdvance", "--site", "fixture", "--body",
                 '{"recordId":"r1","version":1}', "--idempotency-key", "advance1", "--confirm", proof)
    assert result["stage"] == "qualified" and result["version"] == 2
    assert run(*advance, "--confirm", proof) == result
    advance[-1] = "advance2"
    run(*advance, "--confirm", run(*advance, "--dry-run")["confirm"], rejected="ROUTE_CONFLICT")
    # A separate scoped MCP identity must satisfy both confirmation layers.
    agent = run("agent", "register", "--name", "fixture-writer", "--role", "reader",
                "--sites", "fixture", "--types", "page", "--ttl", "10m", "--emit-token")
    run("agent", "grant", "--name", "fixture-writer", "--perm", "crm:create")
    identity = dict(env, KLZ_AGENT="fixture-writer", KLZ_TOKEN=agent["token"]["token"])
    with subprocess.Popen([binary, "mcp", "serve", "--dir", site, "--tools", "module_run"],
                          cwd=root, env=identity, text=True, stdin=subprocess.PIPE, stdout=subprocess.PIPE) as host:
        def rpc(method, params):
            host.stdin.write(json.dumps(dict(jsonrpc="2.0", id=1, method=method, params=params)) + "\n")
            host.stdin.flush()
            return json.loads(host.stdout.readline())["result"]

        rpc("initialize", {"protocolVersion": "2025-03-26", "clientInfo": {"name": "fixture", "version": "1"}})
        args = dict(action="crm.create", params={"recordId":"r2","owner":"demo"}, idempotency_key="create2")

        def invoke(**extra):
            return rpc("tools/call", {"name":"module_run", "arguments":dict(args, **extra)})

        preview = invoke()
        assert not preview.get("isError"), "MCP preview rejected"
        envelope = json.loads(preview["content"][0]["text"])
        digest = envelope["data"]["digest"]
        assert invoke(dry_run=False, digest=digest).get("isError")
        confirm = dict(dry_run=False, digest=digest, confirm_token=envelope["confirm_token"])
        assert not invoke(**confirm).get("isError"), "MCP confirmation rejected"
        assert invoke(**confirm).get("isError"), "MCP single-use token reused"
        host.stdin.close()
        assert host.wait(timeout=10) == 0
    assert run("run", "crm.get", "-p", "recordId=r2")["stage"] == "new"
    # Two independently confirmed intents race on the same optimistic version.
    def compete(key):
        args = ["run", "crm.advance", "-p", "recordId=r2", "-p", "version=1", "--idempotency-key", key]
        proof = run(*args, "--dry-run")["confirm"]
        return [binary, *args, "--confirm", proof, "--format", "json"]

    commands = [compete("advance-r2-a"), compete("advance-r2-b")]
    def execute(argv):
        result = subprocess.run(argv, cwd=site, env=env, capture_output=True, text=True)
        envelope = json.loads(result.stdout)
        return "ok" if envelope["ok"] else envelope["error"]["code"]

    with ThreadPoolExecutor(max_workers=2) as pool:
        assert sorted(pool.map(execute, commands)) == ["ROUTE_CONFLICT", "ok"]
    assert run("run", "crm.get", "-p", "recordId=r2")["version"] == 2
    args = ["run", "crm.advance", "-p", "recordId=r2", "-p", "version=2", "--idempotency-key", "invalid-stage"]
    run(*args, "--confirm", run(*args, "--dry-run")["confirm"], rejected="ROUTE_CONFLICT")
    run("module", "check", "crm")
    run("check")
    lock = (site / "klozon.lock").read_bytes()
    (site / "modules/crm/sql/get.mysql.sql").write_text("SELECT id FROM m_crm__opportunities WHERE site=:site")
    run("route", "check", rejected="digest changed")
    assert not run("change", "plan")["gatePassed"]
    assert (site / "klozon.lock").read_bytes() == lock
    print("CRM selection, activation, confirmation, replay, stale version and digest checks passed")
