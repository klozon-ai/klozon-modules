"""Emit a reproducible inventory of the last pre-migration source tree."""
import hashlib
import json
from pathlib import Path
import subprocess
import tarfile
import io

ROOT = Path(__file__).resolve().parents[1]
REV = "dd8546a2e17f6f2e40b340d2cc60ff237a3b4b06"
BASE = f"https://raw.githubusercontent.com/klozon-ai/klozon-modules/{REV}/"
OWNERS = {
    "commerce": "commerce + identity + payment adapters",
    "receipt": "receipt module",
    "support": "ai-support + SDK ai-chat",
    "agent-host": "optional Python host",
    "lead-triage": "crm", "outreach": "crm + outreach-review",
    "funnel-review": "analytics", "seo-audit": "page-review", "cmo": "workflow",
}


def digest(data):
    return "sha256:" + hashlib.sha256(data).hexdigest()


def inventory():
    data = subprocess.check_output(["git", "archive", REV], cwd=ROOT)
    with tarfile.open(fileobj=io.BytesIO(data)) as tree:
        files = {f.name: tree.extractfile(f).read() for f in tree if f.isfile()}
    catalog = "dist/modules.json"
    packages = {}
    for item in json.loads(files[catalog])["modules"]:
        path = "dist/" + item["file"]
        if digest(files[path]) != item["integrity"] or path in packages:
            raise ValueError(path)
        packages[path] = dict(version=item["version"], integrity=item["integrity"], url=BASE + path)
    if set(packages) != {p for p in files if p.endswith(".tgz")}:
        raise ValueError("unindexed archives")
    names = {p.split("/")[1] for p in files if p.startswith("services/")}
    references = {}
    for name in sorted(names | {p.split("/")[0] for p in files if p.endswith("/module.yaml")}):
        references[name] = sorted(p for p, body in files.items()
                                  if not p.endswith(".tgz") and name.encode() in body)
    return dict(revision=REV, targets=OWNERS, files=sorted(files),
                native=sorted(p for p in files if p.endswith((".go", "go.mod", "go.sum", "Makefile"))),
                manifests={p: json.loads(body) for p, body in files.items()
                           if p.startswith("services/") and p.endswith(".json") and
                           ("protocol" in json.loads(body) or p.endswith("/package.json"))},
                catalog=dict(url=BASE + catalog, integrity=digest(files[catalog])),
                packages=packages, references=references)


if __name__ == "__main__":
    print(json.dumps(inventory(), indent=2, sort_keys=True))
