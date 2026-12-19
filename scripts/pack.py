"""Build and verify the static module catalog in an isolated workspace."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
ENV = {k: v for k, v in os.environ.items() if not k.startswith(("KLZ_", "KLOZON_"))}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--klz", default="klz")
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    cli = shutil.which(args.klz)
    if not cli:
        parser.error("provide --klz /path/to/klz")
    binary = Path(cli).resolve()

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
        names = sorted(p.parent.name for p in ROOT.glob("*/module.yaml"))
        for name in names:
            run(author, "add", ROOT / name)
            run(author, "module", "pack", name, "--test", "--out", dist / (name + ".tgz"))
        pin = run(author, "module", "index", dist)["catalogIntegrity"]
        flags = ["--registry", dist, "--catalog-integrity", pin]
        results = run(consumer, "module", "search", *flags)
        if sorted(x["entry"]["name"] for x in results["matches"] if x["compatible"]) != names:
            raise RuntimeError("headless compatibility check failed")
        for name in names:
            run(consumer, "add", name, *flags)
        passed = run(consumer, "module", "test")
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
        if set(f.name for f in target.glob("*.tgz")) != set(f.name for f in dist.glob("*.tgz")):
            raise RuntimeError("unexpected archives in dist")
        print(len(names), "modules,", sum(len(m["passed"]) for m in passed), "fixtures,", pin)


if __name__ == "__main__":
    main()
