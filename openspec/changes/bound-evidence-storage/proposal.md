# Bound storage growth for retained originals

## Why

Small changes to HTML can produce a full new object on every check, even when interpretation results can be reused. The cleanup path also needs to account for references from reviews and regional projections before operators can rely on scheduled expiration.

## What Changes

- Give administrators a read-only retention preview with reasons for protection and estimates for unique objects. Measure actual host usage separately.
- Protect live dependencies during cleanup, retry interrupted object deletion safely and offer an opt-in daily schedule with bounded work.
- Add transparent, lossless gzip for eligible HTML and JSON. Upgrade readers first, then enable new writes and migrate surviving originals in verified batches.
- Rehearse restore, interruption and rollback on isolated data. Measure the impact before considering changes to acquisition frequency or database history.

## Capabilities

### New Capabilities

- `evidence-storage` covers storage accounting, retention preview and execution, reversible encoding and migration of original bytes.

### Modified Capabilities

None. The [existing history policy](../define-toscana-alert-service/specs/toscana-alert-data/spec.md#requirement-configurable-history-and-ongoing-measure-exceptions) continues to govern expiry. Collection, interpretation equivalence, archival, publication and source acceptance remain unchanged.

## Impact

The work touches the admin CLI, domain retention, document storage, backup and recovery, environment tooling and operational guidance. It requires mixed-format readers across every deployment sharing the bucket. No public API or MCP changes are planned. Installing a timer, modifying a live bucket and cleaning a live database are separate operational steps.
