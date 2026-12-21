# {{name}} business module

Run these commands inside an initialized site after generating the module.

1. Run `klz module test {{name}}` for isolated create, query and replay.
2. Run `klz module migrate {{name}} --dry-run --format json` and apply the reviewed digest with `klz module migrate {{name}} --confirm "$MIGRATION"`.
3. Select create and get from module inspect. Run route check. Grant {{name}}:create and {{name}}:get to the intended Agent, plus view:read and unrestricted type scope for the view.
4. Preview and confirm one record with the commands below.

```sh
klz run {{name}}.create -p id=sample --idempotency-key sample1 --dry-run --format json
klz run {{name}}.create -p id=sample --idempotency-key sample1 --confirm "$REVIEW"
klz run {{name}}.get -p value=sample
klz view run {{prefix}}_get --param value=sample
```

Review module inspect --format json for source paths, schema adoption, permissions and the selection records. To activate a route or view, create a site routes/modules.yaml with schemaVersion: 1, engine: ">=1.1.2" and a moduleActions array containing the selected records. Run klz route check. The installation itself does not grant permissions or register endpoints. Choose an appropriate license before publishing.
