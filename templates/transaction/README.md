# {{name}} transaction module

Use module test to exercise create, conditional advance, replay and query in an isolated database. Review the module migration and apply its digest. Select create, advance and get, then grant their individual permissions plus view:read for get.

```sh
klz run {{name}}.create -p id=sample --idempotency-key create1 --dry-run --format json
klz run {{name}}.create -p id=sample --idempotency-key create1 --confirm "$CREATE_REVIEW"
klz run {{name}}.advance -p id=sample -p version=1 --idempotency-key advance1 --dry-run --format json
klz run {{name}}.advance -p id=sample -p version=1 --idempotency-key advance1 --confirm "$ADVANCE_REVIEW"
klz run {{name}}.get -p value=sample
```

Review module inspect --format json for source paths, schema adoption, permissions and the selection records. To activate a route or view, create a site routes/modules.yaml with schemaVersion: 1, engine: ">=1.1.2" and a moduleActions array containing the selected records. Run klz route check. The installation itself does not grant permissions or register endpoints. Choose an appropriate license before publishing.
