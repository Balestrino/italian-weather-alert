# Design

## Context

See `proposal.md` for motivation. Facts that shape the approach, observed in the checkout on 28 November 2026:

- `compose.yaml` attaches `crawl4ai` to `backend` (internal, with PostgreSQL and RustFS) and `crawl_egress`. `public`, `admin` and `worker` call or health-check the crawler at `http://crawl4ai:11235`; `backup` does not.
- `public` and `admin` share the `listeners` network, which the standalone frontend project also joins as an external network. `admin` listens on `0.0.0.0:8081` inside its container and is published on host loopback.
- The administrative boundary (`internal/backoffice/admin.go`) accepts a request whose Host is loopback and whose Origin matches. Its comment states that listener binding is the access boundary. A container that can connect to `admin:8081` can send that Host header.
- With `IWA_CONTAINER_ADMIN=true` the configuration already accepts a host name in `IWA_LISTEN`, and `iwa check` probes the configured listen host.
- `admin` and `worker` also fetch source resources directly, so both need outbound access; `admin` currently gets it through `listeners`.
- Images are referenced by tag in `compose.yaml`, `Dockerfile`, `.github/workflows/coverage.yml` and about 25 integration test helpers, which start containers with `--pull=never`. Workflow actions are referenced by major tag.
- The changelog gate (`repository-change-history`) checks every commit in a push or pull request and has no exemption for automated authors. CI does not build the application image.
- The frontend reads `/health/ready` (not rate limited) and `/v1/sources/coverage` (rate limited, and it stores a saved view) on every page request, with no cache. A later page of a saved view is an immutable snapshot.
- Upstream: RustFS 1.0.7 and Crawl4AI 0.9.6 are current. RustFS 1.0.1–1.0.5 release notes mention storage and IAM migrations at startup. The Crawl4AI notes list no change to the HTTP interface, which is not proof of none.
- The development host has about 2 GB of free disk and a running development stack. Earlier capacity work asks for builds and test stacks to run one at a time.

## Goals / Non-Goals

**Goals:**

- A compromised crawler cannot reach the database, the object store or the administrative interface over the stack's networks.
- The administrative interface is reachable only through its published port.
- What runs is what was reviewed: third-party content changes only through a commit.
- Updates are proposed regularly without weakening the change history.
- The two lagging services are upgraded with evidence that retained data and the crawl contract survive.
- Status-page visitors cannot exhaust the frontend's backend budget.

**Non-Goals:**

- Filtering the crawler's outbound traffic to private address ranges. The crawler can still reach whatever its egress network routes to, including the Docker host's own addresses and private networks. Closing that needs a filtering forward proxy or host firewall rules, with their own design and rollout; it is recorded as a documented residual and a candidate follow-up.
- Per-visitor throttling of the status page. The frontend sees its reverse proxy, not the visitor; identifying visitors would need a trusted-proxy configuration of its own. Throttling belongs to the proxy in front of it.
- Pinning Alpine packages installed in the application image. Alpine removes old package versions from its repositories, so exact pins break rebuilds; the base image digest fixes the starting point.
- A PostgreSQL major upgrade or an Alpine release change.
- Changing any running installation without explicit authorization at that time.

## Decisions

### 1. A crawl network and an administrative ingress network

Networks after the change:

| Network | Internal | Members |
| --- | --- | --- |
| `backend` | yes | public, admin, worker, backup, postgres, rustfs |
| `crawl` | yes | public, admin, worker, crawl4ai |
| `crawl_egress` | no | crawl4ai |
| `listeners` | no | public (and the frontend project) |
| `admin_ingress` | no | admin |
| `inference_egress`, `backup_egress` | no | worker; backup |

`crawl4ai` leaves `backend`, so PostgreSQL and RustFS are neither resolvable nor routable from it. `public` joins `crawl` only because readiness for every role includes the crawler; being reachable from the crawler is harmless for a public listener. `worker` has no listener.

`admin` leaves `listeners` and joins `admin_ingress` alone, with the network-scoped alias `admin-ingress`, and listens on `admin-ingress:8081`. The alias resolves inside the container to its address on that network only, so the listener is bound to one interface: nothing on `backend`, `crawl` or `listeners` can connect, whatever Host header it sends. `admin_ingress` is the only non-internal network of the service, so the loopback port mapping and outbound source fetches both use it. The container health check probes the configured listen host and presents the loopback authority the administrative boundary expects from a local request; the rehearsal showed this small change in `cmd/iwa` is needed, because the boundary rejects the alias as a Host.

Fallback, used only if binding by alias proves unreliable in the rehearsal (for example a resolution race at start): keep `0.0.0.0:8081` and have the administrative listener close any connection whose local address is not the resolved ingress address. Same requirement, enforced in the accept path.

Alternatives considered:

- *Only move the crawler to its own network.* The administrative service must still share a network with the crawler, and its unauthenticated listener would stay one forged header away.
- *Fixed subnets and address-based rules.* Three projects on one host would need three non-overlapping ranges maintained by operators.
- *Move administrative crawls into worker jobs.* A functional redesign unrelated to the finding.

### 2. Crawler restrictions adopted by evidence

Candidates, tried in this order on a disposable container: `cap_drop: [ALL]`, `security_opt: [no-new-privileges:true]`, `pids_limit` in the base file (the production overlay already sets 512), then a read-only root filesystem with tmpfs for the paths the image writes. Each is kept only if the service becomes healthy and the application's crawler client retrieves a fixture page served inside the disposable project. A candidate that fails is dropped and named in the operations guide with the observed reason. The read-only filesystem is expected to be the hardest and is not required.

### 3. Digest and commit pins, with tests keeping their tags

- Compose and `Dockerfile` use `name:tag@sha256:…`, with the digest of the multi-platform index so every supported architecture resolves. Workflows use `owner/action@<commit> # vX.Y.Z`.
- Integration tests keep `name:tag` and `--pull=never`. A helper reads the pinned references from `compose.yaml`, pulls them and tags them with the plain names; the Coverage workflow and the developer setup both use it.
- The template mode of the deployment check fails when a third-party image in the Compose files, a `FROM` line or a workflow `uses:` lacks its pin, and when an image tag named in a test or workflow differs from the pinned one.

The first pin of each image is the digest of the version already in use, so pinning and upgrading are separate commits. Adding a digest changes the service definition: Compose recreates that container at the next `up`, which belongs to the rollout.

Alternative: one shared Go constant for test images. It would touch every integration helper for no gain over the consistency check.

### 4. Dependabot proposals adopted through a helper

`.github/dependabot.yml` enables weekly updates for `gomod`, `github-actions`, `docker` and `docker-compose`, one group per ecosystem, a small open-proposal limit, and PostgreSQL major versions ignored. Security updates stay as already enabled.

The changelog gate is not changed. A proposal's own commit has no entry, so its changelog job fails by design; its Go, Coverage, Security and image-build jobs are the useful signal. `scripts/adopt-update.py <number>` requires a clean default branch equal to its remote, fetches the proposal head, squashes it into the index, records a dated entry from the proposal title through the existing recorder, and commits. It does not push. After the maintainer pushes, Dependabot closes the proposal itself. An image proposal for RustFS or Crawl4AI is adopted only after the rehearsal in decision 5.

CI gains a job that builds the application image without publishing it, so `Dockerfile` and base image changes are validated on proposals and on ordinary commits.

Alternatives considered:

- *Exempt the bot from the gate.* The default branch would carry change commits without entries, contradicting `repository-change-history`.
- *A workflow that appends an entry commit to the proposal.* The per-commit check still fails on the bot's own commit; rewriting it stops Dependabot from rebasing, and commits pushed with the workflow token do not trigger CI.
- *An own scheduled workflow that opens pull requests.* Pull requests opened with the workflow token do not trigger CI either.

### 5. Upgrades proven by two opt-in integration tests

- *RustFS.* A test, enabled by naming the old and new images, starts the old version on a fresh volume, stores objects through the application's storage client, stops it, starts the new version on the same volume, and verifies identical content, a new write and a read. After it passes with 1.0.0 → 1.0.7, the pin and the two integration helpers move to 1.0.7. Because the 1.0.x line migrates data at startup, the upgrade is treated as one-way: the documented rollback is restoring the volume from the backup taken before the rollout.
- *Crawl4AI.* A test, enabled by naming the image, starts the crawler with the restrictions from decision 2 and a fixture page, and calls the application's client. It asserts success, status, content and internal links. The pin moves to 0.9.6 only after it passes. Rollback is the previous pin; the crawler keeps no state. The 0.9.6 image needs about 6 GB; if the space is not available the pin stays at 0.9.3 and the prerequisite is recorded.

Neither test runs in ordinary CI, which would need both image generations on every run.

### 6. A small read cache in the frontend

Per process, in memory:

- Availability and the first coverage page are each read at most once per `IWA_FRONTEND_CACHE_SECONDS` (default 15, range 1–300). Concurrent requests for the same key share one read. A failure is kept for the same interval, as a failure.
- When a successful page carries a next cursor, the frontend remembers it (up to 256, oldest dropped). A request for a remembered cursor is read once and then served from memory while retained, since it is a snapshot. Any other cursor gets the existing restart message without a read.
- Later-page reads are limited to `IWA_FRONTEND_PAGE_READS_PER_MINUTE` (default 40, range 1–600); beyond it, later pages show the existing temporary-limitation message. First-page and availability reads are outside this limit, being bounded by the interval.
- The page shows the time of the read it displays.

Worst-case reads per minute are `2 × 60 / interval + page rate`: 48 with the defaults, against a default backend allowance of 120. The guide tells operators to keep the sum below the allowance. `Cache-Control: no-store` towards visitors is unchanged.

Alternative: forward the visitor's address so each visitor uses their own backend budget. It needs the backend to trust the frontend as a proxy and the frontend to trust its own proxy, two trust settings for a page that can simply stop multiplying reads.

## Risks / Trade-offs

- [Binding by alias fails at start on some Docker version] → Rehearsed on the tested Compose version; the fallback in decision 1 meets the same requirement.
- [Recreating containers interrupts collection and the listeners briefly] → Rollout is per environment, scheduled and authorized; volumes and secrets are untouched; the previous revision restores the old topology.
- [The frontend project's external network name changes] → It does not: `public` stays on `listeners`.
- [A dropped capability breaks a crawl path not covered by the fixture] → The development rollout checks ordinary collection on real sources before the change is closed; removing the restriction is a one-line revert.
- [RustFS migration cannot be undone] → Synthetic rehearsal first, backup before each rollout, restore as the stated rollback.
- [Pins go stale between proposals] → Weekly proposals; security updates remain immediate.
- [Every Dependabot proposal shows a failed changelog job] → Documented as the intended block on unreviewed merges.
- [The cache shows data up to one interval old] → The observation time is shown; the interval is short and configurable.
- [Disk shortage blocks the Crawl4AI upgrade] → That part stays open without blocking the rest.

## Migration Plan

1. Merge the repository work; nothing running changes.
2. For each environment, when authorized: confirm a recent backup, record current container images and policies privately, then recreate through the environment wrapper. Verify readiness, that the crawler cannot reach the data services or the administrative port, that the administrative interface answers on its published port and private origin, and that an ordinary collection succeeds.
3. Adopt the RustFS and Crawl4AI pins per environment after their rehearsals, with a fresh backup before RustFS.
4. Restart the frontend with the new image to get the read cache; its settings are optional.
5. Rollback: the previous repository revision and a recreate for topology and pins; the previous pin for Crawl4AI; a volume restore for RustFS.

## Open Questions

None that change what is built. Whether and when to roll out to development and staging is an operator decision taken when those tasks are reached.

## Revised access controls

Run role provisioning under the existing admin migration on both empty and
retained databases. Use explicit relation grants, including pagination writes.
Mount separate read credentials only for enabled public copies. Keep browser
Basic authentication inside SSH or private HTTPS with the existing origin
checks. Bind Docker to loopback in every environment. Move direct development
reader access to an optional host socket that requires the filter and binds
only to the mesh device. The relay shares one client rate budget.
