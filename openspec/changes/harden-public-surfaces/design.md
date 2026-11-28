# Design

## Context

See `proposal.md` for motivation. Constraints that shape the approach:

- A saved view is written by `publicview.Store.Create` for every initial query, including results that fit one page, because `dataset_version` lets a caller reread the same snapshot through the other interface. The only cleanup is the deletion of expired rows inside that insert.
- Default `evaluation_time` is the serving instant, so two identical requests produce different normalized requests and different request hashes.
- All views share one configured lifetime, and `public_query_views` already has an index on `expires_at`.
- The request budget is an in-memory sliding window keyed by a canonical address string (`limit.go`), used for both direct peers and trusted forwarded clients.
- `/docs` is one embedded HTML file with a CDN `<script>` and a four-line inline initializer; documentation routes set headers in one place.
- `inferenceEndpoint` validates chat and OCR endpoints and already special-cases the `local-openai-chat` adapter; `LoadEmbedding` already requires HTTPS.
- CI requires a dated changelog entry in every change commit, with no exemption for automated authors.
- A development stack runs from this checkout's Compose project. Nothing here may stop, recreate or reconfigure it.

## Goals / Non-Goals

**Goals:**

- Put a fixed ceiling on database growth caused by anonymous queries without refusing service.
- Make the per-client budget meaningful for IPv6.
- Remove the possibility that a changed CDN file executes on the API origin.
- Fail closed when a provider credential would travel unencrypted.
- Give vulnerability reports and dependency advisories a channel.

**Non-Goals:**

- Crawler network isolation and container hardening for Crawl4AI. It changes the Compose topology, recreates running services and belongs with `harden-environment-operations`, where it can be rehearsed.
- Upgrading RustFS and Crawl4AI images. Each needs a rollout against retained data and a real crawl; the Crawl4AI image is several gigabytes and cannot be verified from repository tests.
- Pinning images by digest and workflow actions by commit. With no automated updates (see the next item) pins would go stale; the workflows use first-party actions with a read-only token and no secrets.
- Dependabot version-update pull requests. Every such commit would fail the per-commit changelog gate defined by `repository-change-history`. Alerts and security updates are enabled instead.
- A separate budget for status-page visitors. The frontend's reads share one budget by design, and `public-system-status` already requires it to report rate limiting; throttling visitors belongs to the reverse proxy in front of it.
- Changing the public contract, MCP tools, cursor format or view lifetime.

## Decisions

### 1. Count bound with oldest-first eviction, enforced in the insert

`Store` receives a maximum and `Create` removes, in the same statement that deletes expired rows and inserts the new one, every unexpired view beyond the newest `maximum - 1` ordered by `expires_at DESC, id`. Because all views share one lifetime, expiry order equals creation order and the existing index serves the ordering; no migration is needed. Concurrent inserts can exceed the bound by the number of in-flight requests until the next insert, which is acceptable for a storage ceiling.

The bound is `IWA_PUBLIC_VIEW_MAX_STORED`, default 2,000, accepted range 1–100,000, read only for the public role and passed through `compose.yaml`. At a few hundred kilobytes per large view this keeps the table in the low hundreds of megabytes while allowing about one new query per second for a full lifetime before any eviction. An evicted view is indistinguishable from an expired one to clients: `Get` returns not found, which already maps to `cursor_expired`.

Alternatives considered:

- *Refuse new views at the bound.* Turns a storage problem into denial of service for every caller.
- *Byte budget.* More precise, but needs a stored size column, a migration and a running-sum scan per insert. The count bound with documented sizing is enough; the setting can be lowered where views are large.
- *Do not store single-page results.* Would break rereading a `dataset_version` through the other interface.
- *Reuse a view with the same request hash.* Default evaluation time makes every request distinct, so nothing would be reused.
- *Per-client view quota.* The per-client request budget already limits one client; the gap is the sum over many clients.

### 2. Canonical client identity masks IPv6 to /64

`canonicalAddress` returns the IPv4 address unchanged and, for an IPv6 address, the masked /64 prefix. It is the single point used for peers and trusted forwarded addresses, so both paths change together. Trusted-proxy matching keeps using full addresses. The MCP rate-limit metadata keeps `partition: client_ip`; documentation and server instructions describe the /64 rule.

Alternative: a configurable prefix length. Rejected as unneeded configuration; /64 is the standard subscriber allocation, and shorter prefixes would merge unrelated customers.

### 3. Subresource integrity plus a route-specific content security policy

The page references the Scalar standalone bundle at an exact version with `integrity="sha384-…"` and `crossorigin="anonymous"`. The digest is computed from the file fetched from jsDelivr at implementation time and recorded in the page and in `docs/backend/public-api-mcp.md` with the update procedure.

The `/docs` response carries a content security policy whose `script-src` lists the CDN origin and the SHA-256 hash of the inline initializer, computed once at startup from the embedded page so the two cannot drift. Remaining directives (`style-src`, `font-src`, `img-src`, `connect-src 'self'`, `frame-ancestors 'none'`, `base-uri 'none'`) are set to the minimum the pinned bundle needs, established by loading the page in a browser and reading the console. `script-src` is the security-relevant directive; the others may be loosened if the bundle requires it.

The bundle moves to the current release (1.85.0 at review time). If that release does not render cleanly under the policy, the version stays at 1.72.0 with the same protections.

Alternative: embed the bundle in the binary and use `script-src 'self'`. Rejected: several megabytes in the repository and image, a third-party notice to maintain, and no integrity gain over a digest.

### 4. HTTPS required unless the adapter is the local one

`inferenceEndpoint` accepts `http://` only when the adapter is `local-openai-chat`, the adapter that already requires an explicit endpoint and model and never inherits the shared remote key. Any other adapter requires HTTPS. The local fallback loader is unchanged. The existing test that pairs an arbitrary adapter name with an `http://` endpoint moves to the local adapter.

Alternative: allow `http://` for loopback or private addresses. Rejected: hostnames such as service names cannot be classified without resolution, and the local adapter already expresses the intent.

### 5. Dependency refresh verified by the existing suites

Update `klauspost/compress` (advisory not reachable, fixed in 1.20.2), `pgx`, `minio-go` and the MCP SDK to their current releases, and `govulncheck` in the Security workflow. Verification is the race-enabled unit suite, the integration suites that exercise PostgreSQL and RustFS in disposable containers using images already present locally, and `govulncheck`. An update that fails a suite is dropped from this change and recorded, rather than adapted.

### 6. Repository posture through settings and one file

`SECURITY.md` points to GitHub private vulnerability reporting, so no personal contact address is published. Settings changed through the GitHub API: private vulnerability reporting, Dependabot alerts, Dependabot security updates, and a ruleset on `main` blocking deletion and non-fast-forward pushes. Direct pushes to `main` stay allowed, matching the current working model. `CONTRIBUTING.md` links the policy.

## Risks / Trade-offs

- [A client paginating slowly loses its view during a burst] → It receives `cursor_expired` and restarts, the documented recovery. The default leaves room for sustained traffic; the bound is configurable.
- [Callers behind one IPv6 /64, such as a campus network, now share a budget] → Same published rule as IPv4 callers behind one address; the allowance is configurable.
- [The pinned bundle needs a looser policy than expected, or a later Scalar release changes its resource loading] → Directives other than `script-src` are adjusted from the browser console at implementation time; the version is exact, so nothing changes until a deliberate update.
- [An operator runs a remote adapter over `http://`] → Startup fails with the setting named. The documented local-primary configuration already uses the local adapter for its `http://` endpoints and is unaffected; the release notes call this out.
- [A dependency update changes behaviour not covered by tests] → Minor-version updates within the same major versions; integration suites cover the database and object-store paths; rollback is reverting `go.mod`.
- [Security-update pull requests fail the changelog job] → Expected; the maintainer adds the entry when taking the update. Alerts still arrive.

## Migration Plan

1. Merge; no schema migration.
2. Before rolling out a worker image, confirm no remote adapter uses an `http://` endpoint.
3. Roll out the public listener image through the usual targeted procedure. `IWA_PUBLIC_VIEW_MAX_STORED` is optional.
4. Rollback is the previous image; no data is rewritten and existing views remain readable by either version.
