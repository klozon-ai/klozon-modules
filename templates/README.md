# Third-party backend module templates

Use `klz module init sample --template business --dry-run` to preview the default backend example. Built-ins also support data, query, transaction, workflow and script. Use an explicit path such as `--template ./templates/business` for local source. For a trusted template catalog, supply `--template-registry` and its independently obtained `--template-catalog-integrity`. The archive digest is independently verified.

Template files contain only name and prefix variables. No generation hook executes. Each generated directory has a single module.yaml. Replace the license placeholder before publishing. Adopt optional schemas and workflows via site contract review. Install source, inspect, migrate with the reviewed digest, select desired route or view actions in routes/modules.yaml, then grant the exact discovered permissions. Existing site contracts and installation locks remain intact.

Run `python3 scripts/check_templates.py /path/to/klz` for the isolated author/consumer matrix. Template archives are separate from the formal module catalog.

Generate the separate catalog with `python3 scripts/pack_templates.py` and verify its reproducibility using `python3 scripts/pack_templates.py --check`. The catalog is stored in templates/catalog/. The verification command prints the SHA-256 of templates.json. Use that independently reviewed digest with:

```sh
klz module init example --template query --template-registry /path/to/klozon-modules/templates/catalog --template-catalog-integrity "$CATALOG_DIGEST" --dry-run
```

The six author/consumer recipes are also included in the normal scripts/pack.py verification.
