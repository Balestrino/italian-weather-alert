# Tasks

## 1. Bounded saved views

- [x] 1.1 Add `IWA_PUBLIC_VIEW_MAX_STORED` (default 2,000, range 1–100,000) to the public role configuration and pass it through `compose.yaml`; verify with configuration tests for the default, the bounds and an invalid value, and with `scripts/check-deployment-config.py`.
- [x] 1.2 Make `publicview.Store` remove the oldest unexpired views beyond the bound in the insert statement, and wire the configured bound in `cmd/iwa`; verify with a PostgreSQL integration test that inserts past a small bound and asserts the row count, that the newest views survive and that an evicted view returns not found.
- [x] 1.3 Verify through the HTTP and MCP transports that a cursor and a dataset version for an evicted view both yield `cursor_expired`, and that the query that triggered the eviction succeeds.
- [x] 1.4 Document the bound, its sizing and early expiry in `docs/backend/public-views.md`; verify the configuration table lists the variable and local links resolve.

## 2. Request budget partition

- [x] 2.1 Mask IPv6 client identities to /64 in the canonical address used by the budget, leaving IPv4 and IPv4-mapped addresses unchanged; verify with unit tests for same-/64 sharing, different /64 networks, IPv4 independence and a forwarded IPv6 client behind a trusted proxy.
- [x] 2.2 State the partition rule in `docs/backend/public-limits.md`, the public usage guide and the MCP server instructions; verify the transport tests that read the instructions still pass.

## 3. Documentation page integrity

- [x] 3.1 Pin the Scalar bundle to the current release with a `sha384` integrity digest computed from the CDN file and `crossorigin="anonymous"`; verify the digest by recomputing it from a fresh download and with a test asserting the attribute's presence and format.
- [x] 3.2 Serve `/docs` with a content security policy whose `script-src` allows only the CDN origin and the hash of the inline initializer computed from the embedded page; verify with a test that recomputes the hash and checks the header, and that the JSON contract routes are unaffected.
- [x] 3.3 Load the page in a browser from a local public handler and confirm the reference renders the public operations with no content security policy violations in the console; if the current release does not render cleanly, keep 1.72.0 with the same protections and record that outcome.
- [x] 3.4 Update `docs/backend/public-api-mcp.md` with the pinned version, the digest update procedure and the policy; verify local links resolve.

## 4. Provider credential transport

- [x] 4.1 Require HTTPS for chat and OCR endpoints unless the adapter is `local-openai-chat`; verify with configuration tests that a remote adapter over `http://` is rejected with the setting named and no secret in the error, and that the local adapter and local fallback remain accepted.
- [x] 4.2 Note the rule in the local inference operations guide and the environment examples; verify the examples still pass `scripts/check-deployment-config.py`.

## 5. Dependency refresh

- [x] 5.1 Update `klauspost/compress`, `pgx`, `minio-go` and the MCP SDK to their current releases and tidy the module; verify with `go build ./cmd/...`, `go vet ./...` and `go test -race ./...`.
- [x] 5.2 Run the integration suites for the packages using PostgreSQL and RustFS with the locally present disposable images; verify they pass, and drop and record any update that fails rather than adapting code to it.
- [x] 5.3 Update `govulncheck` in `.github/workflows/security.yml` and run that version locally; verify it reports no reachable vulnerability and no remaining module advisory fixed by an available release.

## 6. Repository security posture

- [x] 6.1 Add `SECURITY.md` directing reporters to GitHub private vulnerability reporting and link it from `CONTRIBUTING.md`; verify the links resolve and no personal contact address is published.
- [x] 6.2 Enable private vulnerability reporting, Dependabot alerts and Dependabot security updates on the repository; verify each setting by reading it back through the GitHub API.
- [x] 6.3 Add a ruleset on `main` that blocks deletion and non-fast-forward pushes while allowing direct pushes; verify by reading the ruleset back and with a subsequent ordinary push.

## 7. Verification and records

- [x] 7.1 Run the full CI-equivalent checks (changelog tests, race tests, vet, build, deployment configuration check, environment operation tests) and `openspec validate harden-public-surfaces --strict`; verify all pass.
- [x] 7.2 Record changelog entries for the implementation, including the endpoint transport rule as an upgrade note for the next release preparation (no notes file exists before a release is prepared), and update the progress table in `openspec/README.md`; verify `scripts/changelog.py check` accepts the commits.
