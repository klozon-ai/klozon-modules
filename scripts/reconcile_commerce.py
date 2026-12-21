#!/usr/bin/env python3
"""Fail-closed cutover gate for independently exported, normalized snapshots."""
import collections
import hashlib
import json
from pathlib import Path
import re
import sys

# Each export projects the legacy and module keys into the same logical namespace.
KEYS = {
    "users": ("legacy_id",),
    "carts": ("subject",),
    "cart_items": ("subject", "product_slug"),
    "orders": ("order_no",),
    "order_items": ("order_no", "product_slug"),
    "inventory": ("product_slug",),
    "stock_reservations": ("order_no", "product_slug"),
    "order_operations": ("op_id",),
    "payments": ("payment_id",),
    "payment_sessions": ("session_id",),
}
TABLES = list(KEYS)
FIELDS = {
    "users": "legacy_id subject identity_digest",
    "carts": "subject",
    "cart_items": "subject product_slug quantity",
    "orders": "order_no subject status currency total_minor",
    "order_items": "order_no subject product_slug currency unit_price_minor quantity line_total_minor",
    "inventory": "product_slug available reserved",
    "stock_reservations": "order_no subject product_slug quantity status",
    "order_operations": "op_id order_no action request_key_digest input_digest",
    "payments": "payment_id order_no provider provider_trade_no currency amount_minor status",
    "payment_sessions": "session_id payment_id order_no provider session_digest expires_at",
}
NUMERIC = {"version", "quantity", "total_minor", "unit_price_minor", "line_total_minor",
           "available", "reserved", "amount_minor", "expires_at"}
ZERO = ("pendingOutbox", "pendingChannelRequests", "releasedReservationsOnActiveOrders",
        "heldReservationsOnClosedOrders")
MONEY = re.compile("[A-Z]{3}")
SHA = re.compile("[0-9a-f]{64}")
CLOSED = {"cancelled", "refunded"}
ORDER_STATES = CLOSED | {"pending", "closing", "paid", "shipped", "completed", "refunding"}
PAYMENT_STATES = {"pending", "closing", "closed", "failed", "paid", "refunding", "refunded"}


class InvalidSnapshot(ValueError):
    pass


def require(condition, message):
    if not condition:
        raise InvalidSnapshot(message)


def integer(value):
    return type(value) is int and 0 <= value < 2**63


def identifier(value):
    return isinstance(value, str) and bool(value) and value.strip() == value and value.isprintable()


def digest(value):
    raw = json.dumps(value, ensure_ascii=False, allow_nan=False,
                     sort_keys=True, separators=(",", ":")).encode()
    return hashlib.sha256(raw).hexdigest()


def table_digest(table, rows):
    return digest(sorted(rows, key=lambda row: tuple(row[k] for k in KEYS[table])))


def validate_table(name, rows, site):
    require(isinstance(rows, list), f"{name}: expected rows")
    index = {}
    for pos, row in enumerate(rows):
        label = f"{name}[{pos}]"
        require(isinstance(row, dict) and row.get("site") == site, f"{label}: invalid site")
        for field in ["version", *FIELDS[name].split()]:
            value = row.get(field)
            if field in NUMERIC:
                valid = integer(value)
                if field in {"version", "quantity", "expires_at"}:
                    valid = valid and value > 0
            elif field.endswith("_digest"):
                valid = isinstance(value, str) and SHA.fullmatch(value)
            elif field == "currency":
                valid = isinstance(value, str) and MONEY.fullmatch(value)
            else:
                valid = identifier(value)
            require(valid, f"{label}: missing or invalid {field}")
        key = tuple(row[k] for k in KEYS[name])
        require(key not in index, f"{label}: duplicate logical key")
        index[key] = row
    return index


def validate_facts(snapshot, tables):
    subjects = {row["subject"] for row in tables["users"].values()}
    require(len(subjects) == len(tables["users"]), "ambiguous member mapping")
    bindings = {row["identity_digest"] for row in tables["users"].values()}
    require(len(bindings) == len(subjects), "duplicate identity binding")
    for table in ("carts", "cart_items", "orders"):
        for row in tables[table].values():
            require(row["subject"] in subjects, f"{table}: unmapped subject")
    for subject, _ in tables["cart_items"]:
        require((subject,) in tables["carts"], "cart item without cart")

    def order_for(row):
        order = tables["orders"].get((row["order_no"],))
        require(order is not None, "missing parent order")
        return order

    totals = collections.Counter()
    for row in tables["order_items"].values():
        order = order_for(row)
        require(row["subject"] == order["subject"] and row["currency"] == order["currency"],
                "order item owner or currency mismatch")
        amount = row["unit_price_minor"] * row["quantity"]
        require(row["line_total_minor"] == amount, "incorrect line total")
        totals[row["order_no"]] += amount

    by_currency = collections.Counter()
    for row in tables["orders"].values():
        require(row["status"] in ORDER_STATES, "unknown order status")
        require(row["order_no"] in totals and totals[row["order_no"]] == row["total_minor"],
                "order detail total mismatch")
        by_currency[row["currency"]] += row["total_minor"]
    require(sum(by_currency.values()) == snapshot["totalOrderMinor"], "order summary mismatch")
    require(dict(by_currency) == snapshot["totalsByCurrency"], "currency summary mismatch")

    require(tables["order_items"].keys() == tables["stock_reservations"].keys(),
            "order items and reservation keys differ")
    held = collections.Counter()
    for key, row in tables["stock_reservations"].items():
        order = order_for(row)
        item = tables["order_items"].get(key)
        require(item and item["quantity"] == row["quantity"] and order["subject"] == row["subject"],
                "reservation does not match order item")
        require((row["product_slug"],) in tables["inventory"], "reservation without inventory")
        expected = "released" if order["status"] in CLOSED else "held"
        require(row["status"] == expected, "reservation state mismatch")
        if expected == "held":
            held[row["product_slug"]] += row["quantity"]
    for (sku,), row in tables["inventory"].items():
        require(row["reserved"] == held[sku], "inventory reservation mismatch")
    require(sum(held.values()) == snapshot["heldReservationsQty"], "held quantity mismatch")

    requests = set()
    for row in tables["order_operations"].values():
        order = order_for(row)
        key = (order["subject"], row["action"], row["request_key_digest"])
        require(key not in requests, "duplicate operation request key")
        requests.add(key)
    trades = set()
    settled = set()
    for row in tables["payments"].values():
        order = order_for(row)
        require(row["status"] in PAYMENT_STATES, "unknown payment status")
        require((order["total_minor"], order["currency"]) == (row["amount_minor"], row["currency"]),
                "payment does not match order")
        if row["status"] in {"pending", "closing", "refunding"}:
            raise InvalidSnapshot("unresolved payment or refund requires channel reconciliation")
        if row["status"] in {"paid", "refunded"}:
            allowed = {"paid", "shipped", "completed"} if row["status"] == "paid" else {"refunded"}
            require(order["status"] in allowed, "order and payment state mismatch")
            require(row["order_no"] not in settled, "multiple settled payments for one order")
            settled.add(row["order_no"])
            trade = (row["provider"], row["provider_trade_no"])
            require(trade[1] != "pending" and trade not in trades, "missing or duplicate provider trade")
            trades.add(trade)
    for order in tables["orders"].values():
        require(order["status"] not in {"closing", "refunding"}, "unresolved order transition")
        if order["status"] in {"paid", "shipped", "completed", "refunded"}:
            require(order["order_no"] in settled, "missing settled payment")
    for row in tables["payment_sessions"].values():
        payment = tables["payments"].get((row["payment_id"],))
        require(payment and row["order_no"] == payment["order_no"] and row["provider"] == payment["provider"],
                "session does not match payment")


def validate(snapshot):
    require(isinstance(snapshot, dict), "expected JSON object")
    require(type(snapshot.get("schemaVersion")) is int and snapshot["schemaVersion"] == 1,
            "expected normalized snapshot schemaVersion 1")
    require(identifier(snapshot.get("site")), "invalid site")
    expected = {"schemaVersion", "site", "cutoff", "outboxWatermark", "totalOrderMinor",
                "totalsByCurrency", "heldReservationsQty", "tables", "counts", "checksums", *ZERO}
    require(set(snapshot) == expected, "missing or unexpected evidence fields")
    for field in ("cutoff", "outboxWatermark", "totalOrderMinor", "heldReservationsQty", *ZERO):
        require(integer(snapshot.get(field)), f"missing or invalid {field}")
    require(snapshot["cutoff"] > 0, "missing freeze point")
    for field in ZERO:
        require(snapshot[field] == 0, f"{field} blocks cutover")
    totals = snapshot.get("totalsByCurrency")
    require(isinstance(totals, dict) and all(MONEY.fullmatch(k) and integer(v) for k,v in totals.items()),
            "invalid currency totals")
    for field in ("tables", "counts", "checksums"):
        require(isinstance(snapshot.get(field), dict) and set(snapshot[field]) == set(TABLES),
                f"{field} must cover all ten tables")
    tables = {}
    for name in TABLES:
        rows = snapshot["tables"][name]
        tables[name] = validate_table(name, rows, snapshot["site"])
        count = snapshot["counts"][name]
        require(integer(count) and count == len(rows), f"{name}: count mismatch")
        require(snapshot["checksums"][name] == table_digest(name, rows), f"{name}: checksum mismatch")
    validate_facts(snapshot, tables)


def reconcile(source, target):
    issues = []
    for label, snapshot in (("source",source),("target",target)):
        try:
            validate(snapshot)
        except InvalidSnapshot as exc:
            issues.append(f"{label}: {exc}")
    if issues:
        return issues
    for key in ("site", "cutoff", "outboxWatermark", "totalOrderMinor", "totalsByCurrency", "heldReservationsQty"):
        if source[key] != target[key]:
            issues.append(f"{key} mismatch")
    for name in TABLES:
        if source["counts"][name] != target["counts"][name]:
            issues.append(f"{name}: count differs")
        if source["checksums"][name] != target["checksums"][name]:
            issues.append(f"{name}: normalized records differ")
    return issues


def unique_object(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result, "duplicate JSON key")
        result[key] = value
    return result


def reject_number(_):
    raise InvalidSnapshot("only integer numeric fields are supported")


def read_snapshot(path):
    return json.loads(Path(path).read_text(encoding="utf-8"), object_pairs_hook=unique_object,
                      parse_constant=reject_number, parse_float=reject_number)


def main(args):
    if args == ["--self-test"]:
        import unittest
        suite = unittest.defaultTestLoader.loadTestsFromName("test_reconcile_commerce")
        return int(not unittest.TextTestRunner().run(suite).wasSuccessful())
    if len(args) != 2:
        print("Usage: reconcile_commerce.py source.json target.json | --self-test",file=sys.stderr)
        return 2
    try:
        require(not Path(args[0]).samefile(args[1]), "source and target must be independent files")
        issues = reconcile(*(read_snapshot(path) for path in args))
    except (OSError, ValueError, RecursionError):
        print("BLOCKER: malformed or unreadable migration evidence", file=sys.stderr)
        return 2
    for issue in issues:
        print(f"BLOCKER: {issue}", file=sys.stderr)
    if issues:
        return 1
    print("OK: ten normalized tables, monetary totals, reservations and outbox watermarks reconciled")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
