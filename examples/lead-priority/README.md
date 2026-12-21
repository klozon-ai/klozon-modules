# Synthetic lead-priority comparison

This private fixture compares the existing lead-triage script against a named SQL view over stored synthetic Booleans. It is excluded from the published module catalog. The engine's TestLeadPriorityParity runs all 16 combinations with independent sites, consent withdrawal, empty results and truncation checks on SQLite and optional isolated PostgreSQL and MySQL databases.
