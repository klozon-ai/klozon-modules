# ai-support

Optional backend AI support module for Klozon. Delivers reviewed prompts, synchronous streaming chat workflow, session retention, satisfaction feedback, consented lead intake, human handoff, and restricted statistics views.

This module ships **backend contracts only** — no browser UI, no Go code, and no model SDK credentials. Frontends (official `@klozon-ai/ai-chat` or custom UI) connect through the site's same-origin proxy to `POST /api/v1/workflows/stream` and explicitly selected `/api/v1/ext/{id}` routes.

## Capabilities

- `aiSupport`: Gates support workflow, sessions, feedback, leads, handoffs, and stats.
- `aiSupportRetention`: Independently gates message body retention (`messageRecord`, `sessionHistory`, `sessionPurge`). Default disabled so no conversation text is stored unless explicitly enabled.

## Tables (`m_ai_support__`)

- `m_ai_support__sessions`
- `m_ai_support__messages`
- `m_ai_support__feedback`
- `m_ai_support__leads`
- `m_ai_support__handoffs`
