# {{name}} named query

Run module test, select get from module inspect, grant {{name}}:get and view:read to an Agent with reader role or above and unrestricted type scope. Run `klz run {{name}}.get -p value=sample` or `klz view run {{prefix}}_get --param value=sample`. No migration is required.

Review module inspect --format json for source paths, schema adoption, permissions and the selection records. To activate a route or view, create a site routes/modules.yaml with schemaVersion: 1, engine: ">=1.1.2" and a moduleActions array containing the selected records. Run klz route check. The installation itself does not grant permissions or register endpoints. Choose an appropriate license before publishing.
