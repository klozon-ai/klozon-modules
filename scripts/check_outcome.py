"""Rehearse the existing outcome-review package and compare workflow."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT=Path(__file__).resolve().parents[1]
ENV={k:v for k,v in os.environ.items() if not k.startswith(("KLZ_","KLOZON_"))}


def verify(binary):
    source=ROOT/"packages/outcome-review"
    with tempfile.TemporaryDirectory() as temp:
        site=Path(temp)
        def run(*args):
            p=subprocess.run([binary,*args,"--format","json"],cwd=site,env=ENV,capture_output=True,text=True)
            if p.returncode:raise RuntimeError(args[:3],p.stdout[:400])
            return json.loads(p.stdout)["data"]
        run("new","fixture","--headless","--git=false")
        site/="fixture"
        preview=run("add",source,"--dry-run")
        assert not (site/"modules/outcome-review").exists()
        run("add",source,"--confirm",preview["digest"])
        assert (site/"changes/outcome-review").is_dir()
        assert not (site/"modules/outcome-review").exists()
        run("add",source/"modules/outcome-review")
        assert len(run("module","test","outcome-review")["passed"])==4
        (site/"workflows").mkdir(exist_ok=True)
        shutil.copyfile(source/"workflows/outcome-review.yaml",site/"workflows/outcome-review.yaml")
        agent=run("agent","register","--name","analyst","--role","reader","--sites","fixture","--types","*","--ttl","10m","--emit-token")["token"]["token"]
        for perm in ("workflow:read","workflow:run","workflow:observe","review:compare"):
            run("agent","grant","--name","analyst","--perm",perm)
        fixture=json.loads((source/"modules/outcome-review/tests/propose.json").read_text())
        args=[]
        for k,v in fixture["params"].items():
            args.extend(["-p",k+"="+(v if isinstance(v,str) else json.dumps(v))])
        job=run("workflow","run","outcome-review","--key","fixture",*args,"--token",agent)["id"]
        assert run("runs","work","--once","--token",agent)[job]=="done"
        assert run("runs","show",job,"--token",agent)["outputs"]["compare"]==fixture["expected"]
        print("Outcome-review package staging, four fixtures and comparison workflow passed")


if __name__=="__main__":
    verify(Path(sys.argv[1]).resolve())
