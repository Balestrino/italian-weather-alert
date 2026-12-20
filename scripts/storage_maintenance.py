#!/usr/bin/env python3
"""Measure or maintain one explicitly selected IWA environment."""

from __future__ import annotations

import argparse
import datetime as dt
import fcntl
import json
import os
from pathlib import Path
import subprocess
import sys
import time

from environment_config import Environment, PROJECTS, ROOT

VOLUMES = {"postgres": "/var/lib/postgresql/data", "rustfs": "/data"}
FIELDS = ("OriginalBytes", "Objects", "StoredBytes", "StoredObjects", "PendingRetries")
UTC = dt.timezone.utc


def command(env, *args):
    # The wrapper applies the same project selection as interactive operations.
    return subprocess.check_output(
        [str(ROOT / "scripts/compose-env.sh"), env.name, "exec", "-T", *args],
        cwd=ROOT, stderr=subprocess.PIPE, timeout=1000)


def volume_bytes(env, service):
    try:
        return int(command(env, service, "du", "-sk", VOLUMES[service]).split()[0]) * 1024
    except (subprocess.SubprocessError, IndexError, ValueError):
        return None


def available(env):
    # Fail closed when the data filesystem cannot be measured. A shared
    # filesystem may hold both volumes, so never add their free space.
    sizes = []
    for service, path in VOLUMES.items():
        fields = command(env, service, "df", "-Pk", path).splitlines()[-1].split()
        sizes.append(int(fields[-3]) * 1024)
    return min(sizes)


def summarize(sample, history, today):
    result = dict(sample)
    used = sample["used"]
    result["above_review_threshold"] = used * 10 > (used + sample["available"]) * 7
    yesterday = history.get(str(today - dt.timedelta(days=1)), {})
    result["sustained"] = result["above_review_threshold"] and yesterday.get(
        "above_review_threshold", False)
    for days in (7, 30):
        # Only compare daily boundaries with uninterrupted measurements.
        window = [history.get(str(today - dt.timedelta(days=i)), {})
                  for i in range(days, 0, -1)] + [sample]
        changes = {}
        for key in ("used", "postgres", "rustfs", "OriginalBytes", "StoredBytes"):
            values = [entry.get(key) for entry in window]
            changes[key] = None if None in values else values[-1] - values[0]
        net = changes["used"]
        changes["estimated_days_free"] = (
            sample["available"] * days // net if net and net > 0 else None)
        result[f"net_{days}d"] = changes
    return result


def sample_usage(env):
    fs = os.statvfs(ROOT)
    data = {"used": (fs.f_blocks - fs.f_bfree) * fs.f_frsize,
            "available": fs.f_bavail * fs.f_frsize}
    for service in VOLUMES:
        data[service] = volume_bytes(env, service)
    try:
        inventory = json.loads(command(env, "admin", "/iwa", "storage-inventory"))
    except (subprocess.SubprocessError, ValueError):
        inventory = {}
    for key in FIELDS:
        value = inventory.get(key)
        data[key] = value if type(value) is int and value >= 0 else None
    return data


def write_json(path, value):
    pending = path.with_suffix(".tmp")
    pending.write_text(json.dumps(value) + "\n")
    pending.replace(path)


def daily_report(env, directory, now):
    path = directory / "samples.json"
    history = json.loads(path.read_text()) if path.exists() else {}
    today = now.date()
    sample = sample_usage(env)
    # Manual reports outside the daily sampling window cannot become a
    # partial first/last day in a forecast.
    boundary = now.hour == 0 and now.minute < 15
    result = summarize(sample, history if boundary else {}, today)
    if boundary:
        history[str(today)] = dict(sample, above_review_threshold=result["above_review_threshold"])
        write_json(path, {key: history[key] for key in sorted(history)[-31:]})
    elif str(today) in history:
        latest = summarize(history[str(today)], history, today)
        for key in ("net_7d", "net_30d", "sustained"):
            result[key] = latest[key]
    result["observed_utc"] = now.isoformat()
    result["daily_boundary"] = boundary
    return result


def check(directory, now):
    marker = directory / "last-success.json"
    if not marker.exists():
        return False
    last = dt.datetime.fromisoformat(json.loads(marker.read_text())["completed"])
    return dt.timedelta() <= now - last < dt.timedelta(hours=26)


def run(args, directory):
    now = dt.datetime.now(UTC)
    if args.action == "check":
        return {"recent_cleanup": check(directory, now)}
    env = Environment(args.environment)
    if args.action == "report":
        return daily_report(env, directory, now)
    if args.action == "cleanup":
        # Release the evidence lock between batches. Bound work even if
        # a large backlog or a cycle prevents further progress.
        # A legacy image accepts the destructive command but lacks the
        # shared preview selector. Reject it before the first deletion.
        preview = json.loads(command(env, "admin", "/iwa", "retention-cleanup", "--dry-run"))
        if "Selected" not in preview or "PolicyVersionID" not in preview:
            raise RuntimeError("retention preview unavailable")
        start = time.monotonic()
        batches = []
        for _ in range(4):
            batch = json.loads(command(env, "admin", "/iwa", "retention-cleanup"))
            batches.append(batch)
            if batch["FailedObjects"] or (batch["Oversized"] and not batch["DeletedVersions"]):
                raise RuntimeError("cleanup needs operator review")
            if not (batch["Deferred"] or batch["PendingObjects"]) or time.monotonic() - start > 240:
                break
        write_json(directory / "last-success.json",
                   {"completed": dt.datetime.now(UTC).isoformat()})
        return {"cleanup_succeeded": True, "batches": batches}
    if args.action == "preview":
        return json.loads(command(env, "admin", "/iwa", "retention-cleanup", "--dry-run"))
    free = 0 if args.action.startswith("preview-") else available(env)
    return json.loads(command(env, "admin", "/iwa", "storage-convert",
                              args.action, args.after, str(free)))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("environment", choices=PROJECTS)
    parser.add_argument("action", choices=("report", "check", "preview", "cleanup",
                                           "preview-gzip", "preview-raw", "gzip", "raw"))
    parser.add_argument("--after", default="-")
    args = parser.parse_args()
    directory = ROOT / ".local/operations/storage" / args.environment
    os.umask(0o077)
    directory.mkdir(mode=0o700, parents=True, exist_ok=True)
    with (directory / "maintenance.lock").open("a") as lock:
        if args.action != "check":
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        result = run(args, directory)
    print(json.dumps(result, sort_keys=True))
    return 0 if result.get("recent_cleanup", True) else 1


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (OSError, RuntimeError, subprocess.SubprocessError, ValueError, IndexError, KeyError):
        sys.exit("Storage maintenance unavailable or already running. Inspect the selected environment privately.")
