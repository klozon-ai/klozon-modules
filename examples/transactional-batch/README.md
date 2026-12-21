# Transactional projection and batch example

Requires an engine supporting route collections. Copy measurement.yaml into the site's schemas directory and install the module directory with klz add. Review and apply its migration, then copy the selection from module inspect into routes/modules.yaml. Enable only the permissions needed for sample:record and content:measurement:read. Populate published measurement records with value fields. The batch stores hundredths with exact decimal conversion. Its final query checks that the count matches the number of processed rows. Use a new batch ID for a new intent.

```sh
klz run batch-sample.record -p batch=batch1 -p 'items=[{"slug":"first"},{"slug":"second"}]' --idempotency-key batch1 --dry-run --format json
klz run batch-sample.record -p batch=batch1 -p 'items=[{"slug":"first"},{"slug":"second"}]' --idempotency-key batch1 --confirm "$REVIEW" --format json
```

The example is outside the formal catalog. It uses ordinary module migrations and explicit action adoption.

The adjust action requires independent approval through sample:approve. Use a separate reviewer with sample:adjust and sample:approve, and pass the preview's approvalDigest using --approve-digest together with the original confirmation and key. The original writer submits the confirmed request after approval. For notify, explicitly add automaticFor: [notifier] to its site selection and grant sample:notify only to the named machine Agent. The default action requires confirmation if no automatic selection is configured.

Test the complete example using `python3 scripts/check_batch.py /path/to/klz` from the module repository.
