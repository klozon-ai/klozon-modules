#!/usr/bin/env python3
"""Zero-Go release gate for klozon-modules.

Fails if any Go source, go.mod, go.sum, or retired native Go service directories
exist anywhere in the module repository.
"""
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
FORBIDDEN_DIRS = {"services", "services/commerce", "services/receipt", "services/support", "services/agent-host"}
FORBIDDEN_NAMES = {"go.mod", "go.sum"}


def check_zero_go(root: Path) -> list[str]:
    violations: list[str] = []
    for rel in sorted(FORBIDDEN_DIRS):
        if (root / rel).exists():
            violations.append(f"retired native Go service directory still exists: {rel}")
    for path in root.rglob("*"):
        if ".git" in path.parts or "node_modules" in path.parts:
            continue
        if path.is_file():
            rel = path.relative_to(root).as_posix()
            if path.name in FORBIDDEN_NAMES or path.suffix == ".go":
                violations.append(f"forbidden Go file in module repository: {rel}")
    return violations


if __name__ == "__main__":
    issues = check_zero_go(ROOT)
    if issues:
        for msg in issues:
            print(f"ZERO-GO GATE FAILED: {msg}", file=sys.stderr)
        raise SystemExit(1)
    print("OK: klozon-modules passed zero-Go distribution boundary check")
