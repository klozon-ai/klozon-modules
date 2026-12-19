"""Reference protocol v1 consumer. No provider SDK, prompt or business rules."""
import argparse
import json
import os
from pathlib import Path
import shutil
import signal
import subprocess
import sys
import tempfile
import time


class Stopped(Exception):
    pass


def stop(*_):
    raise Stopped()


def terminate(proc):
    if proc.poll() is None:
        if os.name == "posix":
            os.killpg(proc.pid, signal.SIGTERM)
        else:
            proc.terminate()
        try:
            proc.wait(timeout=3)
        except subprocess.TimeoutExpired:
            if os.name == "posix":
                os.killpg(proc.pid, signal.SIGKILL)
            else:
                proc.kill()
            proc.wait()


class Host:
    def __init__(self, opts):
        self.opts = opts
        self.site = opts.site.resolve(strict=True)
        self.binary = shutil.which(opts.klz)
        if not self.binary or not (self.site / "klozon.yaml").is_file():
            raise ValueError("explicit workspace and CLI required")
        self.binary = str(Path(self.binary).resolve())
        self.state = opts.state.resolve()
        self.state.mkdir(mode=0o700, parents=True, exist_ok=True)
        if self.state.stat().st_mode & 0o077:
            raise ValueError("state directory must be private")
        self.env = {k: v for k, v in os.environ.items() if k in
                    ("PATH", "HOME", "SYSTEMROOT", "TMPDIR", "TEMP", "KLZ_TOKEN", "KLZ_AGENT",
                     "KLZ_STRICT", "KLZ_CONFIG", "KLZ_ENV", "KLZ_AUTOMATION_TASK_LEASE")}
        self.env.update({k:v for k,v in os.environ.items() if k.startswith("KLZ_ARTIFACT_")})
        if not self.env.get("KLZ_AGENT") or not self.env.get("KLZ_TOKEN"):
            raise ValueError("the host needs its own KLZ_AGENT and KLZ_TOKEN")
        self.pending = self.state / "pending.json"
        if os.name == "posix":
            import fcntl
            self.lock = (self.state / "consumer.lock").open("a")
            fcntl.flock(self.lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        binding = {"site": str(self.site), "agent": self.env["KLZ_AGENT"], "profile": self.env.get("KLZ_ENV", "")}
        identity = self.state / "identity.json"
        if not identity.exists():
            with identity.open("x") as f:
                json.dump(binding, f)
        if json.loads(identity.read_text()) != binding:
            raise ValueError("wrong identity for state directory")

    def record(self, status, job=None):
        body = {"protocol": 1, "at": int(time.time()), "agent": self.env["KLZ_AGENT"],
                "state": status, "run": job}
        with tempfile.NamedTemporaryFile(dir=self.state, mode="w", delete=False) as tmp:
            json.dump(body, tmp)
        os.replace(tmp.name, self.state / "health.json")
        print(json.dumps(body), flush=True)

    def cli(self, *args, receipt=None, timeout=15):
        env = self.env.copy()
        if receipt:
            env["KLZ_TASK_CLAIM"] = receipt
        proc = subprocess.run([self.binary, *args, "--format", "json"], cwd=self.site,
                              env=env, capture_output=True, timeout=timeout, stdin=subprocess.DEVNULL)
        if proc.returncode:
            raise RuntimeError("KLZ rejected " + " ".join(args[:2]))
        body = json.loads(proc.stdout)
        if not body["ok"]:
            raise RuntimeError("unexpected CLI response")
        return body["data"]

    def transition(self, action, job, *flags, receipt=None):
        args = ("runs", action, job, *flags)
        plan = self.cli(*args, "--dry-run", receipt=receipt)
        return self.cli(*args, "--confirm", plan["digest"], receipt=receipt)

    def consume(self, task):
        job = task["id"]
        if task["due"] and self.opts.reclaim != job:
            self.record("reconcile_expired", job)
            return
        if not self.pending.exists():
            with self.pending.open("x") as journal:
                json.dump({"id": job, "agent": self.env["KLZ_AGENT"]}, journal)
                journal.flush()
                os.fsync(journal.fileno())
        elif self.opts.reclaim != job:
            raise RuntimeError("unresolved work")
        lease = self.transition("claim", job)
        self.opts.reclaim = None
        receipt = lease["claim"]
        body = {key: lease[key] for key in ("id", "step", "input", "output")}
        body.update(protocol=1, workflow=task["workflow"], agent=self.env["KLZ_AGENT"])
        self.record("leased", job)
        env = {k: v for k, v in self.env.items() if k in ("PATH", "SYSTEMROOT")}
        for key in self.opts.forward:
            if key.startswith("KLZ_") or key not in os.environ:
                raise ValueError("invalid adapter environment allowlist")
            env[key] = os.environ[key]
        with tempfile.TemporaryDirectory() as d:
            answer = Path(d) / "answer.json"
            request = Path(d) / "input.json"
            if self.opts.read_artifact:
                ref = body["input"]["artifactId"]
                if not isinstance(ref, str) or not ref or ref.startswith("-"):
                    raise ValueError("invalid artifact reference")
                body["attachment"] = self.cli("artifact", "get", ref, "--out", Path(d)/"input.bin")
            request.write_text(json.dumps(body))
            with request.open("rb") as src, answer.open("wb") as dst:
                proc = subprocess.Popen(self.opts.adapter, env=env, cwd=d, stdin=src, stdout=dst,
                                        stderr=subprocess.DEVNULL, start_new_session=True)
                deadline = time.monotonic() + self.opts.timeout
                try:
                    while True:
                        remaining = lease["expires"] - time.time()
                        if remaining <= 0 or time.monotonic() > deadline or answer.stat().st_size > self.opts.max_bytes:
                            raise RuntimeError("lease or adapter limit exceeded")
                        try:
                            proc.wait(timeout=min(remaining / 3, 5, max(.01, deadline-time.monotonic())))
                            break
                        except subprocess.TimeoutExpired:
                            lease = self.cli("runs", "heartbeat", job, receipt=receipt,
                                             timeout=min(10, max(.1, lease["expires"] - time.time())))
                            self.record("renewed", job)
                finally:
                    terminate(proc)
            if proc.returncode == 10:
                # Only this explicit code asserts no external effect occurred.
                self.transition("fail", job, receipt=receipt)
                outcome = "reported_failure"
            elif proc.returncode == 0 and answer.stat().st_size <= self.opts.max_bytes:
                if self.opts.artifact_name:
                    result = json.loads(answer.read_bytes())
                    if not isinstance(result, dict) or "artifactId" in result:
                        raise ValueError("expected object without artifactId")
                    self.cli("runs", "heartbeat", job, receipt=receipt)
                    upload = ["artifact","put","--run",job,"--step",body["step"],
                              "--name",self.opts.artifact_name,"--file",Path(d)/"artifact.bin"]
                    for peer in self.opts.share:
                        upload += ["--share",peer]
                    plan = self.cli(*upload,"--dry-run",receipt=receipt)
                    item = self.cli(*upload,"--confirm",plan["digest"],receipt=receipt,timeout=60)
                    result["artifactId"] = item["id"]
                    answer.unlink()
                    with answer.open("x") as payload:
                        json.dump(result,payload)
                self.transition("complete", job, "--file", answer, receipt=receipt)
                outcome = "submitted"
            else:
                raise RuntimeError("unknown adapter outcome")
        self.pending.unlink()
        self.record(outcome, job)

    def serve(self):
        features = self.cli("version").get("features", {})
        if (self.opts.read_artifact or self.opts.artifact_name) and features.get("artifacts") != 1:
            raise RuntimeError("artifact support required")
        if features.get("host") != 1 or features.get("collaboration", 0) < 2:
            raise RuntimeError("incompatible CLI")
        if self.pending.exists():
            pending = json.loads(self.pending.read_text())
            if not self.opts.reclaim or pending != {"id": self.opts.reclaim, "agent": self.env["KLZ_AGENT"]}:
                self.record("reconcile", pending["id"])
                return 2
        while True:
            self.record("polling")
            offset = 0
            first_expired = None
            while True:
                flags = ["--wait", str(self.opts.wait)] if offset == 0 else ["--offset", str(offset)]
                rows = self.cli("runs", "tasks", "--isolated", "--available", "--limit", "50", *flags,
                                timeout=self.opts.wait + 15)
                ready = [r for r in rows if (r["id"] == self.opts.reclaim if self.opts.reclaim else not r["due"])]
                if rows and not ready and not first_expired:
                    first_expired = rows[0]["id"]
                if ready or len(rows) < 50:
                    break
                offset += len(rows)
            if self.opts.reclaim and not ready:
                self.record("reconcile", self.opts.reclaim)
                return 2
            if ready:
                self.consume(ready[0])
            elif first_expired:
                self.record("reconcile_expired", first_expired)
                if self.opts.once:
                    return 2
                time.sleep(max(1, self.opts.wait))
            else:
                self.record("idle")
            if self.opts.once:
                return 0


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--site", type=Path, required=True)
    parser.add_argument("--state", type=Path, required=True)
    parser.add_argument("--klz", default="klz")
    parser.add_argument("--wait", type=int, default=15, choices=range(1, 61))
    parser.add_argument("--timeout", type=int, default=600)
    parser.add_argument("--max-bytes", type=int, default=1048576)
    parser.add_argument("--once", action="store_true")
    parser.add_argument("--reclaim", help="run ID reconciled by an operator")
    parser.add_argument("--artifact-name", help="store adapter artifact.bin and insert the returned artifactId")
    parser.add_argument("--read-artifact", action="store_true", help="fetch input.artifactId to private input.bin")
    parser.add_argument("--share", action="append", default=[], help="explicit recipient for adapter outputs")
    parser.add_argument("--forward", action="append", default=[])
    parser.add_argument("adapter", nargs=argparse.REMAINDER)
    opts = parser.parse_args()
    if opts.adapter[:1] == ["--"]:
        opts.adapter.pop(0)
    if not opts.adapter or not 0 < opts.timeout <= 86400 or not 0 < opts.max_bytes <= 8388608:
        parser.error("supply bounded limits and an adapter command after --")
    signal.signal(signal.SIGTERM, stop)
    signal.signal(signal.SIGINT, stop)
    host = Host(opts)
    try:
        return host.serve()
    except Stopped:
        host.record("reconcile" if host.pending.exists() else "stopped")
        return 2 if host.pending.exists() else 0
    except Exception:
        host.record("reconcile" if host.pending.exists() else "unavailable")
        return 2 if host.pending.exists() else 1


if __name__ == "__main__":
    try:
        sys.exit(main())
    except Exception:
        sys.exit("Host setup failed. Check site, private state and process credentials.")
