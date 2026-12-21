# {{name}} manual workflow

Select the get action and explicitly adopt workflows/{{name}}.yaml into the site's workflows directory. Register {{name}}-worker with reader role, site scope and unrestricted type scope. Grant workflow:read, workflow:run and {{name}}:get. Use the worker's token for workflow check, workflow run with an explicit key, and runs work --once. The module test verifies the query fixture without enabling a schedule.

Review module inspect --format json for source paths, schema adoption, permissions and the selection records. To activate a route or view, create a site routes/modules.yaml with schemaVersion: 1, engine: ">=1.1.2" and a moduleActions array containing the selected records. Run klz route check. The installation itself does not grant permissions or register endpoints. Choose an appropriate license before publishing.
