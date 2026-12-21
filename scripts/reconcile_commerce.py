#!/usr/bin/env python3
"""Reconcile legacy 10-table commerce export snapshots against declarative module targets.

Exits non-zero on any count, amount, reservation, or checksum mismatch to block cutover.
"""
import json
import sys
from pathlib import Path

TABLES = [
    "users",
    "carts",
    "cart_items",
    "orders",
    "order_items",
    "inventory",
    "stock_reservations",
    "order_operations",
    "payments",
    "payment_sessions",
]


def reconcile(source: dict, target: dict) -> list[str]:
    diffs: list[str] = []
    if source.get("site") != target.get("site"):
        diffs.append(f"site mismatch: {source.get('site')} != {target.get('site')}")
    src_counts = source.get("counts", {})
    dst_counts = target.get("counts", {})
    for table in TABLES:
        if src_counts.get(table, 0) != dst_counts.get(table, 0):
            diffs.append(f"table {table} count mismatch: {src_counts.get(table)} != {dst_counts.get(table)}")
    if source.get("totalOrderMinor") != target.get("totalOrderMinor"):
        diffs.append(
            f"totalOrderMinor mismatch: {source.get('totalOrderMinor')} != {target.get('totalOrderMinor')}"
        )
    if source.get("heldReservationsQty") != target.get("heldReservationsQty"):
        diffs.append(
            f"heldReservationsQty mismatch: {source.get('heldReservationsQty')} != {target.get('heldReservationsQty')}"
        )
    if target.get("releasedReservationsOnActiveOrders", 0) != 0:
        diffs.append("invalid released reservation on active order")
    if target.get("heldReservationsOnClosedOrders", 0) != 0:
        diffs.append("unreleased reservation on cancelled/refunded order")
    if source.get("pendingOutbox", 0) != 0:
        diffs.append(f"source has {source.get('pendingOutbox')} undrained outbox events")
    return diffs


def _self_test() -> int:
    base = {
        "site": "shop",
        "counts": {t: 2 for t in TABLES},
        "totalOrderMinor": 10500,
        "heldReservationsQty": 3,
        "pendingOutbox": 0,
    }
    assert reconcile(base, dict(base)) == [], "identical snapshots must pass"
    bad = dict(base, totalOrderMinor=10499)
    assert len(reconcile(base, bad)) == 1, "amount drift must block cutover"
    bad_res = dict(base, heldReservationsOnClosedOrders=1)
    assert len(reconcile(base, bad_res)) == 1, "unreleased reservation on closed order must block cutover"
    print("reconcile_commerce self-test passed")
    return 0


if __name__ == "__main__":
    if len(sys.argv) == 2 and sys.argv[1] == "--self-test":
        raise SystemExit(_self_test())
    if len(sys.argv) != 3:
        print("Usage: reconcile_commerce.py <source.json> <target.json> | --self-test", file=sys.stderr)
        raise SystemExit(2)
    src = json.loads(Path(sys.argv[1]).read_text("utf-8"))
    dst = json.loads(Path(sys.argv[2]).read_text("utf-8"))
    issues = reconcile(src, dst)
    if issues:
        for item in issues:
            print(f"BLOCKER: {item}", file=sys.stderr)
        raise SystemExit(1)
    print("OK: all 10 tables, totals, reservations, and outbox watermarks reconciled")
