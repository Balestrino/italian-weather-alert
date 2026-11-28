# Proposal

## Why

The 28 November 2026 security review of the public checkout found no exploitable flaw in request handling, but it identified four places where an anonymous caller or a misconfiguration can cost more than intended, and a repository that publishes no way to report a vulnerability privately. The reachable Go vulnerabilities found by the same review are already fixed (Go 1.27.4, `golang.org/x/net` 0.63.0); this change covers the remaining findings.

- Every initial anonymous query stores its complete result in PostgreSQL for the view lifetime, with no ceiling on how many views exist. A saved municipality situation can reach several hundred kilobytes, so callers spread over many addresses can grow the database without exceeding any per-address budget.
- The request budget is keyed on the full client address. An IPv6 subscriber normally controls a whole /64 network and can therefore claim an unlimited number of budgets.
- `/docs` executes a script from a public CDN on the API origin with no integrity digest and no content security policy.
- Remote chat and OCR endpoints accept plain `http://`, so a mistyped endpoint sends the provider credential unencrypted. The embedding endpoint already requires HTTPS.
- The repository is public with dependency alerts disabled, no security policy and an unprotected default branch.

## What Changes

- Bound the number of unexpired saved public query views. When the bound is reached the oldest views are removed first; their cursors and dataset versions receive the existing explicit expiry response. New queries are never refused because of the bound.
- Partition the anonymous request budget by IPv4 address and by IPv6 /64 network, for direct peers and for forwarded clients behind a trusted proxy. Publish the rule with the other limits.
- Load the interactive documentation bundle only at an exact version with a subresource integrity digest, and serve `/docs` with a content security policy restricting script execution to that bundle and the page's own initializer. Update the bundle to the current release.
- **BREAKING** (configuration): reject a non-HTTPS chat or OCR endpoint unless its adapter is the explicit local one (`local-openai-chat`). A runtime configured with a remote adapter over `http://` no longer starts.
- Refresh the remaining Go dependencies reported by the review (`klauspost/compress`, `pgx`, `minio-go`, the MCP SDK) and the `govulncheck` version used by the Security workflow.
- Publish `SECURITY.md` with a private reporting channel; enable private vulnerability reporting, Dependabot alerts and Dependabot security updates; protect `main` from deletion and force pushes.

Not included, each for a stated reason in `design.md`: crawler network isolation, third-party service image upgrades (RustFS, Crawl4AI), image digest and workflow action pinning, automated version-update pull requests, and a separate request budget for status-page visitors.

## Capabilities

### New Capabilities
- `service-hardening`: protective limits on anonymous use of the public service, integrity of third-party code served from the public origin, protected transport for provider credentials, and the repository's vulnerability reporting and alerting.

### Modified Capabilities

None. The public access requirements this change refines (usage limits, consistent views) belong to the in-flight `define-toscana-alert-service` change and have no main specification yet; the new requirements are additive and consistent with them.

## Impact

- Code: `internal/backend/publicview` (bounded insert), `internal/backend/transport/httpapi` (budget partition, `/docs` headers and page), `internal/backend/config` (view bound setting, endpoint scheme rule), `cmd/iwa` (wiring).
- Configuration: new optional `IWA_PUBLIC_VIEW_MAX_STORED` on the public role, passed through `compose.yaml`. Existing deployments keep working without it. Remote adapters over `http://` must move to HTTPS or to the local adapter before upgrading.
- Public behaviour: a saved view can end before `view_expires_at` under sustained load; clients already handle `cursor_expired` by restarting. IPv6 callers in one /64 now share a budget. No contract, schema or MCP tool changes.
- Dependencies: `go.mod`/`go.sum`, `.github/workflows/security.yml`, the pinned Scalar bundle version.
- Documentation: `docs/backend/public-views.md`, `public-limits.md`, `public-api-mcp.md`, local inference operations, `SECURITY.md`, `CONTRIBUTING.md`, `CHANGELOG.md`.
- Repository settings on GitHub (alerts, private reporting, branch rule). No database migration. No running service is changed by this change; rollout follows the usual image procedure.
