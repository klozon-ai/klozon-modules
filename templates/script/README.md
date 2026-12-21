# {{name}} script module

The original echo sample uses the existing read-only JavaScript runtime. Run `klz module test {{name}}` and `klz run {{name}}.echo -p value=sample` with schema:read permission.

Review module inspect --format json for source paths, schema adoption, permissions and the selection records. To activate a route or view, create a site routes/modules.yaml with schemaVersion: 1, engine: ">=1.1.2" and a moduleActions array containing the selected records. Run klz route check. The installation itself does not grant permissions or register endpoints. Choose an appropriate license before publishing.
