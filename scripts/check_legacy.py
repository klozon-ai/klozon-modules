"""Replay historical catalog versions without replacing any installed module."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import shutil
import sys
import tempfile

ROOT=Path(__file__).resolve().parents[1]
ENV={k:v for k,v in os.environ.items() if not k.startswith(("KLZ_","KLOZON_"))}


def verify(binary):
    for catalog in sorted((ROOT/"legacy/catalogs").iterdir()):
        raw=(catalog/"modules.json").read_bytes()
        pin="sha256:"+hashlib.sha256(raw).hexdigest()
        assert pin.split(":")[1]==catalog.name
        listed=json.loads(raw)["modules"]
        for item in listed:
            assert "sha256:"+hashlib.sha256((catalog/item["file"]).read_bytes()).hexdigest()==item["integrity"]
        with tempfile.TemporaryDirectory() as tmp:
            site=Path(tmp)
            def run(*args,fail=False):
                proc=subprocess.run([binary,*args,"--format","json"],cwd=site,env=ENV,text=True,capture_output=True)
                if fail:
                    assert proc.returncode
                    return
                if proc.returncode:
                    raise RuntimeError(args[:3],proc.stdout[:400])
                return json.loads(proc.stdout)["data"]
            run("new","fixture","--headless","--git=false")
            site/="fixture"
            if any(m["name"] == "commerce" for m in listed):
                shutil.copyfile(ROOT/"commerce/schemas/product.yaml",site/"schemas/product.yaml")
            flags=["--registry",catalog,"--catalog-integrity",pin]
            for item in listed:
                run("add",item["name"],*flags)
                plan=run("module","migrate",item["name"],"--dry-run")
                if plan.get("pending"):
                    run("module","migrate",item["name"],"--confirm",plan["digest"])
            results=run("module","test")
            before=(site/"klozon.lock").read_bytes()
            if (ROOT/"dist/modules.json").exists():
                latest="sha256:"+hashlib.sha256((ROOT/"dist/modules.json").read_bytes()).hexdigest()
                run("add","crm","--registry",ROOT/"dist","--catalog-integrity",latest,fail=True)
                assert (site/"klozon.lock").read_bytes()==before
                current=json.loads((ROOT/"dist/modules.json").read_text())
                if current.get("transitions"):
                    info=run("module","inspect","lead-triage","--registry",ROOT/"dist","--catalog-integrity",latest)
                    assert any(t["to"]=="crm.leadPriority" for t in info["installation"]["transitions"])
                # Preview a candidate without replacing the pinned installed source.
                (site/"workflows").mkdir(exist_ok=True)
                (site/"connectors").mkdir(exist_ok=True)
                shutil.copyfile(ROOT/"examples/legacy/workflows/crm-sync.yaml",site/"workflows/crm-sync.yaml")
                shutil.copyfile(ROOT/"examples/connectors/records.yaml",site/"connectors/records.yaml")
                candidate=site/"changes"/"official-upgrade"/"modules"/"crm"
                candidate.parent.mkdir(parents=True)
                shutil.copytree(ROOT/"crm",candidate)
                # A commerce-only release leaves CRM unchanged. Exercise the same
                # upgrade guard with a metadata-only change in the disposable copy.
                manifest = candidate/"module.yaml"
                if manifest.read_bytes() == (site/"modules/crm/module.yaml").read_bytes():
                    old = next(m["version"] for m in listed if m["name"] == "crm")
                    manifest.write_text(manifest.read_text().replace("version: "+old, "version: 99.0.0", 1))
                    commerce = candidate.parent/"commerce"
                    shutil.copytree(ROOT/"commerce", commerce)
                    upgrade = run("change","plan","official-upgrade")
                    assert any(a["action"]=="commerce.paymentContext" for a in upgrade["actions"])
                report=run("change","plan","official-upgrade")
                # A metadata-only update can be eligible after the last migration.
                old_crm = next(entry for entry in listed if entry["name"] == "crm")
                added = set(path.name for path in (ROOT/"crm/migrations").glob("*.sql"))
                previous = {Path(path).name for path in old_crm.get("migrations", [])}
                if added - previous:
                    assert not report["gatePassed"] and report["pendingMigrations"]["crm"] > 0
                else:
                    assert not report.get("pendingMigrations", {}).get("crm")
                    assert (site/"modules/crm/module.yaml").read_bytes() != (candidate/"module.yaml").read_bytes()
                assert any(row["action"]=="crm.update" and row["affected"] for row in report["actions"])
                assert any(row["name"]=="crm-sync" for row in report["workflows"])
                assert (site/"klozon.lock").read_bytes()==before
            result=run("run","lead-triage.assess","-p","consent=true","-p","requestedDemo=true","-p","requestedQuote=false","-p","hasTimeline=true")["output"]
            assert result=={"priority":"high","signals":["demo","timeline"]}
            print(f"Historical catalog {catalog.name[:12]}: {len(listed)} modules, {sum(len(r['passed']) for r in results)} fixtures")


if __name__=="__main__":
    verify(Path(sys.argv[1]).resolve())
