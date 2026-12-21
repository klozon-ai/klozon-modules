# {{name}} content projection

Review schemas/{{prefix}}_record.yaml and adopt it into the site's schemas directory through the site change workflow. Review differences if the type exists. The module requires content:{{prefix}}_record:read and {{name}}:list. Create and publish a sample with the adopted schema, run module test, then run `klz run {{name}}.list`.

Review module inspect --format json for source paths, schema adoption, permissions and the selection records. To activate a route or view, create a site routes/modules.yaml with schemaVersion: 1, engine: ">=1.1.2" and a moduleActions array containing the selected records. Run klz route check. The installation itself does not grant permissions or register endpoints. Choose an appropriate license before publishing.
