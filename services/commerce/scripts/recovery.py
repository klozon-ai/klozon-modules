"""Exercise the separately built service and cross-driver restoration with synthetic data."""
from pathlib import Path
import argparse
import json
import os
import runpy
import secrets
import socket
import subprocess
import tempfile
import time
import urllib.request
import urllib.error

ROOT = Path(__file__).resolve().parents[1]
ENGINE = ROOT.parents[2] / "klozon"
ENV = {k:v for k,v in os.environ.items() if not k.startswith(("KLZ_", "KLOZON_", "SHOP_"))}


class Store:
    def __init__(self, sdk):
        self.sdk = sdk

    def create(self, tmp, src, run):
        self.exe = tmp / "klz-shop"
        subprocess.run(["go", "build", "-o", self.exe, "./cmd/klz-shop"], cwd=ROOT, check=True)
        run(tmp, "new", "demo", "--dir", src, "--from-dir",
            ENGINE.parent/"klozon-templates/web/ecommerce-store/template",
            "--git=false", "--install=false")

    def call(self, *args, identity=None, reject=False):
        proc = subprocess.run([self.exe, *args], cwd=self.site, env=identity or self.actor,
                              capture_output=True, text=True, timeout=40)
        if (proc.returncode != 0) != reject:
            raise RuntimeError(args[0], proc.stderr[:180])
        if not reject:
            return json.loads(proc.stdout)["data"]

    def install(self, site, run):
        self.site = site
        def actor(name, *permissions):
            t = run(site, "agent", "register", "--name", name, "--role", "reader",
                    "--sites", "demo", "--types", "product", "--emit-token", "--ttl", "10m")
            for permission in permissions:
                extra = ["--allow-platform"] if permission == "db:migrate" else []
                run(site, "agent", "grant", "--name", name, "--perm", permission, *extra)
            return dict(ENV, KLZ_AGENT=name, KLZ_TOKEN=t["token"]["token"])

        self.actor = actor("shop-operator", "order:write", "order:read", "payment:read")
        self.call("migrate", reject=True)
        migrate = actor("shop-installer", "db:migrate")
        assert len(self.call("migrate", identity=migrate)["applied"]) == 2
        assert self.call("migrate", identity=migrate)["applied"] == []
        run(site,"agent","suspend","--name","shop-installer","--reason","installed")
        self.server = actor("shop-server", "shop:serve")
        self.call("list", identity=self.server, reject=True)

    def seed(self, site, run):
        self.install(site, run)
        run(site,"site","enable-capability","--feature","auth","--site","demo")
        (site/"product.json").write_text('{"slug":"sample","title":"Sample","price":12.35,"currency":"CNY","status":"published"}')
        run(site,"content","apply","--file","product.json")
        self.product = run(site,"content","get","--type","product","--slug","sample")["id"]
        args = ["inventory","--slug","sample","--set","20"]
        digest = self.call(*args,"--dry-run")["digest"]
        self.call(*args,"--confirm","wrong",reject=True)
        self.call(*args,"--confirm",digest)
        self.call(*args,"--confirm",digest,reject=True)
        cfg = dict(self.server, SHOP_PAYMENT_PROVIDER="mock", SHOP_SESSION_SECRET=secrets.token_hex(32))
        self.call("serve",identity=cfg,reject=True)
        with socket.socket() as sock:
            sock.bind(("127.0.0.1",0))
            port=sock.getsockname()[1]
        server=subprocess.Popen([self.exe,"serve","--strict=false","--port",str(port)],cwd=site,env=cfg)
        try:
            for _ in range(80):
                try:
                    with socket.create_connection(("127.0.0.1",port),timeout=1): break
                except OSError: time.sleep(.1)
            (site/"services").mkdir(exist_ok=True)
            contract=(ROOT/"storefront.json").read_text()
            manifest=site/"services/storefront.json"
            manifest.write_text(contract)
            probe=dict(ENV,KLZ_SERVICE_STOREFRONT_URL=f"http://127.0.0.1:{port}")
            health=run(site,"doctor","--intent","services",env=probe)
            assert health["services"][0]["ready"]
            manifest.write_text(contract.replace('"1.0.0"','"1.0.1"'))
            assert not run(site,"doctor","--intent","services",env=probe,reject=True)["ready"]
            manifest.write_text(contract)
            print("Independent service discovery, migration and drift checks verified",flush=True)
            def post(path,data,token="",site="demo"):
                req=urllib.request.Request(f"http://127.0.0.1:{port}/api/v1/{path}?site={site}",
                    data=json.dumps(data).encode(),headers={"Content-Type":"application/json","Authorization":"Bearer "+token})
                with urllib.request.urlopen(req,timeout=5) as res:
                    return json.load(res)["data"]
            try:
                post("auth/register",{},site="other")
                raise AssertionError("wrong site accepted")
            except urllib.error.HTTPError as ex:
                assert ex.code==403
            token=post("auth/register",dict(name="Test",email="test@example.com",password=secrets.token_hex(16)))["token"]
            body=dict(requestKey="checkout-1",customerName="Test",phone="10000",shippingAddress="Test",items=[dict(productSlug="sample",quantity=2,price=1)])
            order=post("orders",body,token)
            self.order=order["id"]
            assert order["totalAmount"]==24.7 and post("orders",body,token)["id"]==self.order
            post("payments",dict(orderId=self.order),token)
            if self.sdk:
                code = """
import assert from 'node:assert/strict';
const {verifySiteService} = await import(process.env.CORE);
const proof = await verifySiteService(process.env.ORIGIN, JSON.parse(process.env.PIN));
assert.equal(proof.ready,true);
const {createStorefront} = await import(process.env.SDK);
const client = createStorefront({baseUrl:process.env.ORIGIN,site:'demo'});
const session = await client.register("sdk@example.invalid", process.env.PASS, "SDK");
const {token} = await client.login("sdk@example.invalid",process.env.PASS);
assert.equal((await client.me(token)).id,session.user.id);
assert.equal((await client.add(token,"sample",2)).items[0].quantity,2);
assert.equal((await client.remove(token,"sample")).items.length,0);
assert.equal((await client.cart(token)).items.length,0);
assert.equal((await client.provider()).provider,"mock");
assert.equal((await client.orders(token)).length,0);
await assert.rejects(client.order(token, process.env.OTHER));
"""
                sdk = ENGINE.parent/"klozon-sdk/packages/storefront/dist/index.js"
                subprocess.run(["node","--input-type=module","-e",code],check=True,timeout=30,
                    env=dict(ENV,SDK=sdk.as_uri(),OTHER=self.order,PASS=secrets.token_hex(16),
                             CORE=(ENGINE.parent/"klozon-sdk/packages/core/dist/index.js").as_uri(),
                             PIN=json.dumps(dict(health["services"][0],site="demo")),
                             ORIGIN=f"http://127.0.0.1:{port}"))
                print("Storefront SDK and independent member sessions verified",flush=True)
        finally:
            server.terminate()
            assert server.wait(timeout=10)==0
        self.verify(site)

    def verify(self, site):
        assert self.site == site
        assert self.call("inventory","--slug","sample")["available"]==18
        detail=self.call("get","--id",self.order)["order"]
        assert detail["totalAmount"]==24.7 and detail["items"][0]["productId"]==self.product
        assert self.call("payments","--id",self.order)[0]["status"]=="pending"


if __name__=="__main__":
    parser=argparse.ArgumentParser()
    parser.add_argument("--sdk",action="store_true")
    args=parser.parse_args()
    containers=[]
    try:
        with tempfile.TemporaryDirectory() as path:
            runpy.run_path(str(ENGINE/"scripts/test-recovery.py"))["drill"](Path(path),containers,Store(args.sdk))
    finally:
        for cid in containers:
            subprocess.run(["docker","rm","-f",cid],stdout=subprocess.DEVNULL)
