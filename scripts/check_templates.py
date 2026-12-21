"""Build and exercise the six module templates in independent workspaces."""
import gzip
import hashlib
import io
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tarfile
import tempfile

ROOT = Path(__file__).resolve().parents[1]
KINDS = ("business", "data", "query", "transaction", "workflow", "script")
ENV = {k: v for k, v in os.environ.items() if not k.startswith(("KLZ_", "KLOZON_"))}


def integrity(data):
    return "sha256:" + hashlib.sha256(data).hexdigest()


def template_catalog(directory):
    entries = []
    for kind in KINDS:
        source = ROOT / "templates" / kind
        out = io.BytesIO()
        with gzip.GzipFile(fileobj=out, mode="wb", mtime=0) as gz:
            with tarfile.open(fileobj=gz, mode="w") as archive:
                for file in sorted(source.rglob("*")):
                    if not file.is_file():
                        continue
                    data = file.read_bytes()
                    member = tarfile.TarInfo(str(file.relative_to(source)))
                    member.size = len(data)
                    member.mode = 0o644
                    archive.addfile(member, io.BytesIO(data))
        name = kind + ".tgz"
        raw = out.getvalue()
        (directory / name).write_bytes(raw)
        entries.append(dict(name=kind, file=name, integrity=integrity(raw)))
    raw = json.dumps(dict(schemaVersion=1, templates=entries), indent=2).encode()
    (directory / "templates.json").write_bytes(raw)
    return integrity(raw)


def verify(binary):
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        dist = root / "dist"
        dist.mkdir()
        templates = root / "templates"
        templates.mkdir()
        pin = template_catalog(templates)

        def run(site, *args, fail=False):
            result = subprocess.run([binary, *args, "--format", "json"], cwd=site,
                                    env=ENV, text=True, capture_output=True)
            if fail:
                assert result.returncode, args[:2]
                return
            if result.returncode:
                raise RuntimeError(args[:3], result.stdout[:350], result.stderr[:100])
            return json.loads(result.stdout)["data"]

        for name in ("author", "consumer"):
            run(root, "new", name, "--headless", "--git=false")
        author, consumer = root / "author", root / "consumer"
        for idx, kind in enumerate(KINDS):
            name = "sample-" + kind
            preview = run(author, "module", "init", name, "--template", kind, "--dry-run")
            assert preview["paths"] and not (author / "modules" / name).exists()
            if idx == 1:
                run(author, "module", "init", name, "--template", str(ROOT / "templates" / kind))
            elif idx == 2:
                run(author, "module", "init", name, "--template", kind, "--template-registry", templates,
                    "--template-catalog-integrity", "sha256:" + "0" * 64, fail=True)
                run(author, "module", "init", name, "--template", kind, "--template-registry", templates,
                    "--template-catalog-integrity", pin)
            else:
                run(author, "module", "init", name, "--template", kind)
            run(author, "module", "init", name, "--template", kind, fail=True)
            for file in (author / "modules" / name / "schemas").glob("*.yaml"):
                shutil.copyfile(file, author / "schemas" / file.name)

            run(author, "module", "check", name)
            run(author, "module", "test", name)
            # Explicit license choice for this disposable fixture.
            (author / "modules" / name / "LICENSE").write_text("SPDX-License-Identifier: Apache-2.0\n")
            run(author, "module", "pack", name, "--test", "--out", dist / (name + ".tgz"))
        catalog = run(author, "module", "index", dist)["catalogIntegrity"]
        flags = ["--registry", dist, "--catalog-integrity", catalog]
        matches = run(consumer, "module", "search", *flags)["matches"]
        assert len(matches) == 6 and sum(item["compatible"] for item in matches) == 5, matches
        selected = []
        for kind in KINDS:
            name = "sample-" + kind
            if kind == "data":
                run(consumer,"add",name,*flags,fail=True)
                run(consumer,"add",name,*flags,"--source-only","--dry-run")
                run(consumer,"add",name,*flags,"--source-only")
                info=run(consumer,"module","inspect",name)
                assert info["issues"]
                for file in (consumer / "modules" / name / "schemas").glob("*.yaml"):
                    shutil.copyfile(file,consumer / "schemas" / file.name)
            else:
                run(consumer, "add", name, *flags, "--dry-run")
                run(consumer, "add", name, *flags)
            info = run(consumer, "module", "inspect", name)["installation"]
            selected += [item["selection"] for item in info.get("routes", {}).values()]
            plan = run(consumer, "module", "migrate", name, "--dry-run")
            if plan.get("pending"):
                run(consumer, "module", "migrate", name, "--confirm", plan["digest"])
            run(consumer, "module", "test", name)
        (consumer / "routes").mkdir(exist_ok=True)
        (consumer / "routes/modules.yaml").write_text(json.dumps(dict(schemaVersion=1, engine=">=1.1.2", moduleActions=selected)))
        run(consumer, "route", "check")
        assert run(consumer, "run", "sample-query.get", "-p", "value=sample")["output"] == [{"value":"sample"}]
        for kind in ("business", "transaction"):
            name = "sample-" + kind
            args = ["run", name + ".create", "-p", "id=record", "--idempotency-key", "create"]
            proof = run(consumer, *args, "--dry-run")["confirm"]
            run(consumer, *args, "--confirm", proof)
            version = 1
            if kind == "transaction":
                args = ["run", name + ".advance", "-p", "id=record", "-p", "version=1", "--idempotency-key", "advance"]
                proof = run(consumer, *args, "--dry-run")["confirm"]
                run(consumer, *args, "--confirm", proof)
                version = 2
            assert run(consumer, "run", name + ".get", "-p", "value=record")["output"] == [{"id":"record","version":version}]
        assert run(consumer, "run", "sample-script.echo", "-p", "value=sample")["output"] == "sample"
        draft=consumer/"fixture.json"
        draft.write_text(json.dumps({"slug":"sample","title":"Sample","label":"fixture"}))
        run(consumer,"content","create","--type","sample_data_record","--site","consumer","--file",draft)
        run(consumer,"content","set-status","--type","sample_data_record","--site","consumer","--slug","sample","--to","published")
        assert run(consumer,"run","sample-data.list")["output"]==[{"slug":"sample","title":"Sample"}]
        (consumer/"workflows").mkdir(exist_ok=True)
        flow=consumer/"modules/sample-workflow/workflows/sample-workflow.yaml"
        shutil.copyfile(flow,consumer/"workflows"/flow.name)
        worker=run(consumer,"agent","register","--name","sample-workflow-worker","--role","reader","--sites","consumer","--types","*","--ttl","10m","--emit-token")["token"]["token"]
        for permission in ("workflow:read","workflow:run","sample-workflow:get"):
            run(consumer,"agent","grant","--name","sample-workflow-worker","--perm",permission)
        assert run(consumer,"workflow","check","sample-workflow","--token",worker)[0]["ready"]
        job=run(consumer,"workflow","run","sample-workflow","--key","sample","--token",worker)["id"]
        run(consumer,"runs","work","--once","--token",worker)
        assert run(consumer,"runs","show",job,"--token",worker)["phase"]=="done"
        reader=run(consumer,"agent","register","--name","sample-view-reader","--role","reader","--sites","consumer","--types","*","--ttl","10m","--emit-token")["token"]["token"]
        identity=dict(ENV,KLZ_AGENT="sample-view-reader",KLZ_TOKEN=reader)
        with subprocess.Popen([binary,"mcp","serve","--dir",consumer,"--tools","module_run"],cwd=root,env=identity,text=True,stdin=subprocess.PIPE,stdout=subprocess.PIPE) as host:
            def rpc(method, params):
                host.stdin.write(json.dumps(dict(jsonrpc="2.0",id=1,method=method,params=params))+"\n")
                host.stdin.flush()
                return json.loads(host.stdout.readline())["result"]
            rpc("initialize",{"protocolVersion":"2025-03-26","clientInfo":{"name":"fixture","version":"1"}})
            args={"name":"module_run","arguments":{"action":"sample-query.get","params":{"value":"sample"}}}
            assert rpc("tools/call",args).get("isError")
            run(consumer,"agent","grant","--name","sample-view-reader","--perm","sample-query:get")
            result=rpc("tools/call",args)
            assert not result.get("isError") and json.loads(result["content"][0]["text"])["data"]["output"]==[{"value":"sample"}]
            host.stdin.close()
            assert host.wait(timeout=10)==0
        schema_path=consumer/"schemas/sample_data_record.yaml"
        schema_original=schema_path.read_bytes()
        schema_path.write_text(schema_original.decode().replace("type: string","type: number"))
        schema_conflict=run(consumer,"module","inspect","sample-data")["installation"]["resources"]
        assert any(r.get("adoption")=="conflict" for r in schema_conflict if r["kind"]=="schemas")
        assert schema_path.read_bytes()!=schema_original
        schema_path.write_bytes(schema_original)
        flow_path=consumer/"workflows"/flow.name
        original=flow_path.read_bytes()
        flow_path.write_bytes(original.replace(b"sample-workflow-worker",b"other-worker"))
        workflow_conflict=run(consumer,"module","inspect","sample-workflow")["installation"]["resources"]
        assert any(r.get("adoption")=="conflict" for r in workflow_conflict if r["kind"]=="workflows")
        assert flow_path.read_bytes()!=original
        flow_path.write_bytes(original)
        lock = (consumer / "klozon.lock").read_bytes()
        edited = consumer / "modules/sample-script/README.md"
        edited.write_text(edited.read_text() + "\nLocal edit.\n")
        run(consumer, "add", "sample-script", *flags, fail=True)
        assert "Local edit." in edited.read_text() and (consumer / "klozon.lock").read_bytes() == lock
        print("Six template recipes: preview, test, package, pinned catalog install, execution and lock preservation passed")


if __name__ == "__main__":
    verify(Path(sys.argv[1]).resolve())
