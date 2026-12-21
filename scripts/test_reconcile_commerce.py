"""Synthetic examples also document the normalized export contract."""
from copy import deepcopy
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

if __package__:
    from .reconcile_commerce import TABLES, digest, reconcile, table_digest
else:
    from reconcile_commerce import TABLES, digest, reconcile, table_digest


def seal(snapshot):
    tables = snapshot["tables"]
    snapshot["counts"] = {name: len(rows) for name, rows in tables.items()}
    snapshot["checksums"] = {name: table_digest(name, rows) for name, rows in tables.items()}
    return snapshot


def example():
    snapshot = dict(schemaVersion=1, site="demo", cutoff=1700000000, outboxWatermark=23,
                    totalOrderMinor=600, totalsByCurrency={"CNY": 600}, heldReservationsQty=2,
                    pendingOutbox=0, pendingChannelRequests=0, releasedReservationsOnActiveOrders=0,
                    heldReservationsOnClosedOrders=0, tables={name: [] for name in TABLES})

    def add(name, **fields):
        snapshot["tables"][name].append(dict(site="demo", version=1, **fields))

    add("users", legacy_id="u1", subject="m1", identity_digest=digest("binding"))
    add("carts", subject="m1")
    add("cart_items", subject="m1", product_slug="sku", quantity=1)
    add("inventory", product_slug="sku", available=8, reserved=2)
    for index, state in enumerate(("paid", "cancelled", "refunded")):
        order = f"order{index}"
        add("orders", order_no=order, subject="m1", status=state, currency="CNY", total_minor=200)
        add("order_items", order_no=order, subject="m1", product_slug="sku", currency="CNY",
            quantity=2, unit_price_minor=100, line_total_minor=200)
        add("stock_reservations", order_no=order, subject="m1", product_slug="sku",
            quantity=2, status="held" if state == "paid" else "released")
        add("order_operations", op_id=f"op{index}", order_no=order, action="checkout",
            request_key_digest=digest(order), input_digest=digest([order, "sku"]))
        if state != "cancelled":
            add("payments", payment_id=f"p{index}", order_no=order, provider="fixture",
                provider_trade_no=f"t{index}", amount_minor=200, currency="CNY", status=state)
            add("payment_sessions", session_id=f"s{index}", order_no=order, provider="fixture",
                payment_id=f"p{index}", session_digest=digest(["session", order]), expires_at=1700000600)
    return seal(snapshot)


class GateTests(unittest.TestCase):
    def test_valid_reordered_snapshot(self):
        source = example()
        target = deepcopy(source)
        for rows in target["tables"].values():
            rows.reverse()
        self.assertEqual(reconcile(source, target), [])

    def test_missing_fields_and_invalid_numbers(self):
        for invalid in ({}, None, [], False):
            self.assertTrue(reconcile(invalid, invalid))
        for key in example():
            partial = example()
            del partial[key]
            self.assertTrue(reconcile(partial, partial), key)
        for key in ("counts", "checksums", "tables"):
            for table in TABLES:
                partial = example()
                del partial[key][table]
                self.assertTrue(reconcile(partial, partial))
        for invalid in (True, -1, 0.0, "0", None, 2**63):
            bad = example()
            bad["pendingOutbox"] = invalid
            self.assertTrue(reconcile(bad, bad))

    def test_both_sides_invalid_even_with_matching_hashes(self):
        for table, field, value in [
            ("users", "subject", "other"), ("cart_items", "quantity", 0),
            ("orders", "total_minor", 201), ("order_items", "line_total_minor", 100),
            ("order_items", "currency", "USD"), ("inventory", "reserved", 1),
            ("stock_reservations", "status", "released"), ("payments", "amount_minor", 201),
            ("payment_sessions", "payment_id", "missing"), ("order_operations", "input_digest", "bad"),
        ]:
            bad = example()
            bad["tables"][table][0][field] = value
            self.assertTrue(reconcile(seal(bad), bad), field)
        bad = example()
        bad["tables"]["users"].append(dict(bad["tables"]["users"][0], legacy_id="u2"))
        self.assertTrue(reconcile(seal(bad), bad))

    def test_equal_totals_different_facts(self):
        for name, field in [("users","identity_digest"), ("order_operations","request_key_digest"),
                            ("order_operations","input_digest"), ("payments","provider_trade_no"),
                            ("payment_sessions","session_digest")]:
            target = example()
            target["tables"][name][0][field] = digest("changed")
            self.assertTrue(reconcile(example(), seal(target)), field)
        target = example()
        target["tables"]["inventory"][0]["available"] += 1
        self.assertTrue(reconcile(target, target))
        self.assertTrue(reconcile(example(), seal(target)))

    def test_cutover_and_pending_work(self):
        for field in ("site", "cutoff", "outboxWatermark", "totalOrderMinor", "heldReservationsQty",
                      "pendingOutbox", "pendingChannelRequests", "releasedReservationsOnActiveOrders",
                      "heldReservationsOnClosedOrders"):
            changed = example()
            changed[field] = 1
            self.assertTrue(reconcile(example(), changed), field)
            self.assertTrue(reconcile(changed, example()), field)

    def test_missing_reservation_or_unresolved_channel(self):
        bad = example()
        bad["tables"]["stock_reservations"].pop()
        self.assertTrue(reconcile(seal(bad), bad))
        for state in ("pending", "closing", "refunding", "failed"):
            bad = example()
            bad["tables"]["payments"][0]["status"] = state
            self.assertTrue(reconcile(seal(bad), bad))

    def test_no_reused_input_or_malformed_evidence(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "sample.json"
            path.write_text(json.dumps(example()))
            command = [sys.executable, Path(__file__).with_name("reconcile_commerce.py"), path, path]
            proc = subprocess.run(command, capture_output=True)
            self.assertEqual(proc.returncode, 2)
            self.assertNotIn(b"OK:", proc.stdout)

    def test_closed_orders_and_mapping(self):
        for table, row, field, value in [
            ("stock_reservations", 1, "status", "held"),
            ("stock_reservations", 2, "status", "held"),
            ("order_items", 1, "subject", "missing"),
            ("orders", 0, "site", "other"),
            ("payments", 1, "status", "paid"),
            ("order_operations", 1, "request_key_digest", digest("order0")),
        ]:
            bad = example()
            bad["tables"][table][row][field] = value
            self.assertTrue(reconcile(seal(bad), bad), field)

    def test_cli(self):
        with tempfile.TemporaryDirectory() as tmp:
            source = Path(tmp)/"source.json"
            target = Path(tmp)/"target.json"
            command = [sys.executable, Path(__file__).with_name("reconcile_commerce.py"), source, target]
            for text, code in [("{}",1), ("not-json",2), ('{"site":"a","site":"a"}',2),
                               (json.dumps(example()),0)]:
                source.write_text(text)
                target.write_text(text)
                proc = subprocess.run(command, capture_output=True)
                self.assertEqual(proc.returncode, code, proc.stderr)
