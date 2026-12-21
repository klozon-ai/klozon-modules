"""Verify the reorganized modules against persistent synthetic facts in a disposable site."""
import json
import os
from pathlib import Path
import subprocess
import shutil
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
ENV = {k:v for k,v in os.environ.items() if not k.startswith(("KLZ_","KLOZON_"))}


def verify(binary):
    with tempfile.TemporaryDirectory() as root:
        site = Path(root)

        def run(*args, reject=None, token=None):
            cmd = [binary, *args, "--format", "json"]
            if token:
                cmd += ["--token", token]
            result = subprocess.run(cmd, cwd=site, env=ENV, text=True, capture_output=True)
            if reject:
                if not result.returncode or reject not in result.stdout + result.stderr:
                    raise RuntimeError(args[:2], reject, result.stdout[:400])
                return
            if result.returncode:
                raise RuntimeError(args[:3], result.stdout[:500], result.stderr[:200])
            return json.loads(result.stdout)["data"]

        run("new","fixture","--headless","--git=false")
        site /= "fixture"
        selections=[]
        for name in ("crm","analytics","revenue","page-review","cmo","lead-triage","funnel-review","outreach","seo-audit"):
            run("add", ROOT/name)
            run("module","test",name)
            info=run("module","inspect",name)["installation"]
            selections += [x["selection"] for x in info.get("routes",{}).values()]
            plan=run("module","migrate",name,"--dry-run")
            if plan.get("pending"):
                run("module","migrate",name,"--confirm",plan["digest"])
        (site/"routes").mkdir(exist_ok=True)
        (site/"routes/modules.yaml").write_text(json.dumps(dict(schemaVersion=1,engine=">=1.1.2",moduleActions=selections)))
        run("route","check")
        for cap in ("crmLocal","analytics","revenue"):
            run("site","enable-capability","--site","fixture","--feature",cap)

        def args(action, params):
            out=["run",action]
            for k,v in params.items():
                out += ["-p",k+"="+(v if isinstance(v,str) else json.dumps(v))]
            return out

        def write(action,params,key, reject=None):
            call=[*args(action,params),"--idempotency-key",key]
            proof=run(*call,"--dry-run")["confirm"]
            result=run(*call,"--confirm",proof,reject=reject)
            if not reject:
                assert run(*call,"--confirm",proof)==result
            return result

        def view(action,**params):
            return run(*args(action,params))["output"]

        common=dict(source="intake",owner="owner",segment="demo",channel="email",nextDay=10,lastDay=0)
        for i in range(16):
            record=dict(common,id=f"r{i:02}",sourceId=f"upstream{i}",consent=bool(i&1),
                        requestedDemo=bool(i&2),requestedQuote=bool(i&4),hasTimeline=bool(i&8))
            write("crm.ingestLead",record,f"lead-{i}")
            if i==15:
                write("crm.ingestLead",dict(record,id="duplicate"),"duplicate",reject="INTERNAL_ERROR")
        rows=view("crm.leadPriority")
        assert len(rows)==16
        for i,row in enumerate(rows):
            old=view("lead-triage.assess",consent=bool(i&1),requestedDemo=bool(i&2),
                     requestedQuote=bool(i&4),hasTimeline=bool(i&8))
            assert row["priority"]==old["priority"] and row["signals"]==",".join(old["signals"]),row
        due=view("crm.dueQueue",day=10)
        anonymous=[dict(id=f"r{i:02}",owner="owner",stage="new",version=1,updatedDay=0,nextDay=10,consent=bool(i&1)) for i in range(16)]
        old_queue=view("crm.queue",records=anonymous,day=10)
        assert [row["id"] for row in due]==sorted(row["id"] for row in old_queue["due"])
        assert len(view("crm.eligibleRecipients",segment="demo",channel="email",day=23))==8
        write("crm.revokeConsent",dict(id="r15",version=1),"revoke")
        assert view("crm.leadPriority")[-1]["priority"]=="hold"
        assert len(view("crm.eligibleRecipients",segment="demo",channel="email",day=23))==7
        write("crm.recordDelivery",dict(campaign="campaign",id="r13",receipt="verified-1",day=10,version=1),"receipt")
        assert len(view("crm.eligibleRecipients",segment="demo",channel="email",day=23))==6
        write("crm.recordDelivery",dict(campaign="campaign",id="r13",receipt="verified-1",day=10,version=2),"receipt-dup",reject="INTERNAL_ERROR")
        write("crm.qualifyLead",dict(id="r13",version=2),"qualify-lead")
        write("crm.winLead",dict(id="r13",version=3),"invalid-win",reject="ROUTE_CONFLICT")
        write("crm.proposeLead",dict(id="r13",version=3),"propose-lead")
        write("crm.winLead",dict(id="r13",version=4),"win-lead")
        assert not any(r["id"]=="r13" for r in view("crm.dueQueue",day=10))
        reader=run("agent","register","--name","old-triage-reader","--role","reader","--sites","fixture","--types","*","--ttl","10m","--emit-token")["token"]["token"]
        run("agent","grant","--name","old-triage-reader","--perm","triage:assess")
        run("run","crm.leadPriority",token=reader,reject="forbidden")
        # Analytics uses one stable cohort and typed events, retaining the old script.
        assert view("analytics.batchStatus",batch="absent")==[]
        assert view("analytics.funnel",batch="absent")==[]
        write("analytics.openBatch",dict(id="batch",source="fixture"),"batch")
        zero=view("analytics.funnel",batch="batch")[0]
        assert not zero["measurable"] and zero["conversion"] is None
        for i in range(3):
            write("analytics.startSession",dict(batch="batch",id=f"s{i}",visitor=f"v{i//2}",
                                                channel="search" if i<2 else "direct",eventId=f"start{i}"),f"session{i}")
        write("analytics.startSession",dict(batch="batch",id="s0",visitor="v0",channel="search",eventId="dup"),"dup",reject="INTERNAL_ERROR")
        write("analytics.convert",dict(batch="batch",id="s0",eventId="bad",version=1),"bad",reject="ROUTE_CONFLICT")
        write("analytics.qualify",dict(batch="batch",id="s0",eventId="qualify",version=1),"qualify")
        write("analytics.convert",dict(batch="batch",id="s0",eventId="convert",version=2),"convert")
        write("analytics.pageView",dict(batch="batch",id="s0",eventId="view",version=3),"view")
        write("analytics.pageView",dict(batch="batch",id="s0",eventId="view",version=4),"repeat-event",reject="INTERNAL_ERROR")
        funnel=view("analytics.funnel",batch="batch")[0]
        assert funnel["started"]==3 and funnel["qualified"]==1 and funnel["converted"]==1
        overview=view("analytics.overview",batch="batch")[0]
        old_report=view("analytics.report",sessions=[
            dict(id="s0",visitor="v0",channel="search",views=2,converted=True),
            dict(id="s1",visitor="v0",channel="search",views=1,converted=False),
            dict(id="s2",visitor="v1",channel="direct",views=1,converted=False)])
        assert all(overview[key]==old_report[key] for key in ("sessions","visitors","views","converted","bounced"))
        old_funnel=view("funnel-review.analyze",stages=[dict(name="started",count=3),dict(name="qualified",count=1),dict(name="converted",count=1)])
        assert abs(float(funnel["conversion"])-old_funnel["conversion"])<1e-9
        # Revenue verifies source/currency, unique transaction key, and exact amounts.
        for source,currency in (("bank-usd","USD"),("bank-cny","CNY")):
            write("revenue.registerSource",dict(id=source,currency=currency),"src-"+source)
        for i,(kind,amount) in enumerate((("capture",1200),("fee",20),("refund",300))):
            write("revenue.recordVerified",dict(source="bank-usd",id=str(i),currency="USD",kind=kind,amount=amount,day=20),"ledger-"+str(i))
        write("revenue.recordVerified",dict(source="bank-usd",id="0",currency="USD",kind="capture",amount=1200,day=20),"dup-ledger",reject="INTERNAL_ERROR")
        write("revenue.recordVerified",dict(source="bank-usd",id="bad",currency="CNY",kind="capture",amount=1,day=20),"wrong-currency",reject="ROUTE_CONFLICT")
        row=view("revenue.income",source="bank-usd")[0]
        old_income=view("revenue.report",transactions=[dict(id="0",currency="USD",kind="capture",amount=1200),dict(id="1",currency="USD",kind="fee",amount=20),dict(id="2",currency="USD",kind="refund",amount=300)])["currencies"][0]
        assert all(int(row[key])==old_income[key] for key in ("captured","refunds","fees","net"))
        assert view("revenue.income",source="bank-cny")[0]["entries"]==0
        assert view("revenue.income",source="unknown")==[]
        write("revenue.recordVerified",dict(source="bank-cny",id="0",currency="CNY",kind="capture",amount=100,day=20),"cny")
        totals={x["currency"]:int(x["net"]) for x in view("revenue.incomeByCurrency")}
        assert totals=={"CNY":100,"USD":880},totals
        write("revenue.recordWatermark",dict(id="bank-usd",version=1,watermark=20),"watermark")
        write("revenue.recordWatermark",dict(id="bank-usd",version=2,watermark=10),"stale-watermark",reject="ROUTE_CONFLICT")
        assert [x for x in view("revenue.sources") if x["id"]=="bank-usd"][0]["watermark"]==20
        assert view("page-review.seoAudit")==view("seo-audit.audit")
        # Adopt the reviewed workflows and verify them using scoped identities.
        for directory in ("workflows","connectors"):
            shutil.copytree(ROOT/"examples"/directory,site/directory,dirs_exist_ok=True)
        ENV["KLZ_CONNECTOR_CRM_DELIVERY_URL"]="https://example.invalid/crm_delivery"
        ENV["KLZ_CONNECTOR_CRM_DELIVERY_TOKEN"]="synthetic-only"
        def register(name,permissions):
            credential=run("agent","register","--name",name,"--role","reader","--sites","fixture","--types","*","--ttl","10m","--emit-token")["token"]["token"]
            for permission in permissions:
                run("agent","grant","--name",name,"--perm",permission)
            return credential
        worker=register("outreach-worker",["workflow:read","workflow:run","crm:eligibleRecipients","connector:crm_delivery:call"])
        reviewer=register("official-reviewer",["workflow:approve"])
        flow="outreach-review"
        job=run("workflow","run",flow,"--key","review-campaign","-p","campaign=campaign-review","-p","segment=demo","-p","channel=email","-p","message=fixture",token=worker)["id"]
        assert run("runs","work","--once",token=worker)[job]=="queued"
        assert run("runs","work","--once",token=worker)[job]=="approval"
        pending=[r for r in run("approval","list",token=reviewer) if r["id"]==job][0]
        write("crm.revokeConsent",dict(id="r11",version=1),"withdraw-before-send")
        run("approval","approve",job,"--confirm",pending["approval"],token=reviewer)
        assert run("runs","work","--once",token=worker)[job]=="failed"
        failure=run("runs","show",job,token=worker)
        assert "recheck" in failure["reason"]
        external=register("crm-worker",["workflow:read","workflow:run","crm:update","connector:records:call"])
        run("workflow","run","crm-sync","--key","blocked",token=external,reject="capability policy denied")
        budgetworker=register("budget-worker",["workflow:read","workflow:run","cmo:plan","cmo:reviewPlan"])
        budget=json.loads((ROOT/"cmo/tests/budget.json").read_text())
        flags=[]
        for k,v in budget["params"].items():
            flags += ["-p",k+"="+(v if isinstance(v,str) else json.dumps(v))]
        job=run("workflow","run","budget-review","--key","budget-review",*flags,token=budgetworker)["id"]
        assert run("runs","work","--once",token=budgetworker)[job]=="queued"
        assert run("runs","work","--once",token=budgetworker)[job]=="approval"
        review=[r for r in run("approval","list",token=reviewer) if r["id"]==job][0]
        run("approval","approve",job,"--confirm",review["approval"],token=reviewer)
        assert run("runs","work","--once",token=budgetworker)[job]=="done"
        final=run("runs","show",job,token=budgetworker)
        assert final["outputs"]["review"]==budget["expected"]
        # Disabling selection leaves persisted data and legacy pure actions intact.
        (site/"routes/modules.yaml").write_text(json.dumps(dict(schemaVersion=1,engine=">=1.1.2",moduleActions=[])))
        run("route","check")
        run("run","crm.leadPriority",reject="not selected")
        assert view("lead-triage.assess",consent=True,requestedDemo=True,requestedQuote=False,hasTimeline=True)["priority"]=="high"
        print("Official CRM, analytics, revenue and SEO persistent facts, replay, scope and legacy comparisons passed")


if __name__=="__main__":
    verify(Path(sys.argv[1]).resolve())
