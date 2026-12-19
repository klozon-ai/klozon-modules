"""Local liveness evidence. No workspace access or credentials required."""
import json
from pathlib import Path
import sys
import time

try:
    root = Path(sys.argv[1])
    health = json.loads((root / "health.json").read_text())
    age = time.time() - health["at"]
    ok = health["state"] in {"leased", "renewed", "polling", "idle", "submitted", "reported_failure"}
    ok = ok and 0 <= age < 90
    print(json.dumps(dict(ok=ok, ageSeconds=int(age), state=health["state"])))
except (OSError, ValueError, KeyError, TypeError, IndexError):
    ok = False
    print(json.dumps(dict(ok=False, state="unverified")))
sys.exit(0 if ok else 1)
