"""Generate a separate deterministic template catalog without publishing it."""
import argparse
from pathlib import Path
import shutil
import tempfile
from check_templates import template_catalog, ROOT

parser = argparse.ArgumentParser()
parser.add_argument("--check", action="store_true")
args = parser.parse_args()
target = ROOT / "templates" / "catalog"
with tempfile.TemporaryDirectory() as tmp:
    source = Path(tmp)
    pin = template_catalog(source)
    if args.check:
        for artifact in source.iterdir():
            assert (target / artifact.name).read_bytes() == artifact.read_bytes(), artifact.name
        assert {p.name for p in target.iterdir()} == {p.name for p in source.iterdir()}
    else:
        target.mkdir(exist_ok=True)
        for artifact in source.iterdir():
            shutil.copyfile(artifact, target / artifact.name)
    print(pin)
