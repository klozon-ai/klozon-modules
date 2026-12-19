---
name: page-review
description: Review a site's published page titles and summaries, and prepare a new draft from approved copy.
---

Run `klz module inspect page-review --format json` first. Verify the mapped schema and current scope. Run `klz run page-review.audit --format json` and report the sample size, threshold, affected slugs and concrete reasons. Confirm the actual rendered copy before recommending edits.

For existing pages use isolated content revisions. For a new page use the propose action with a new slug and verified facts. Review the dry-run output before confirming. Creating a draft does not publish it. Never infer ranking improvements from these checks.
