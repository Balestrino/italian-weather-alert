# Proposal

## Why

The archived `harden-public-surfaces` change fixed the request-handling findings of the 28 November 2026 security review and deliberately left out five items that need a Compose topology change, a rollout against retained data, or a decision about automated commits. They remain open:

- Crawl4AI drives a headless browser over untrusted pages while attached to the same private network as PostgreSQL, RustFS and the unauthenticated administrative listener, and it runs with the image's default privileges. The administrative listener treats its network position as its access boundary: its Host and Origin checks protect an operator's browser, not a request forged by a compromised neighbouring container.
- The third-party images and the workflow actions are referenced by movable tags. RustFS is seven patch releases behind (1.0.0, current 1.0.7) and Crawl4AI three (0.9.3, current 0.9.6).
- Nothing proposes updates. Dependabot alerts and security updates are enabled, but version updates were excluded because a bot commit cannot satisfy the per-commit changelog gate.
- Every visit to the status page costs one rate-limited backend read from the single address of the frontend. About 120 visits a minute make the page report rate limiting to every visitor, and each visit also stores a saved view.

## What Changes

- Move Crawl4AI to a dedicated private network shared only with the services that call it, and remove it from the data network. It keeps its own egress network.
- **BREAKING** (topology): give the administrative listener its own ingress network and bind it only there, so it is reachable through its published port and from no other container. Existing installations must recreate their containers to adopt the new networks.
- Run Crawl4AI with dropped capabilities, no privilege escalation and a process limit, adopting each restriction only after a real crawl succeeds under it.
- Pin every third-party image by digest (Compose, `Dockerfile`, CI) and every workflow action by commit, keeping the readable version next to the pin. Integration tests keep their tag names; CI derives what it pulls from the pinned references.
- Add grouped weekly Dependabot version updates for Go modules, workflow actions and images. The changelog gate stays unchanged: a proposal is adopted with a helper that produces one commit carrying a dated entry, and CI builds the application image so base image proposals are validated.
- Upgrade RustFS to 1.0.7 and Crawl4AI to 0.9.6, each rehearsed on disposable resources before any installation is touched. The 1.0.x RustFS line migrates data on startup, so its rollback is restoring the previous volume, not the previous image.
- Make the status page reuse backend reads for a short interval and forward only cursors it issued, so the number of backend reads no longer depends on the number of visitors.

Not included, each for a stated reason in `design.md`: filtering the crawler's outbound traffic to private address ranges, per-visitor throttling of the status page, pinning Alpine packages, and a PostgreSQL major upgrade.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `service-hardening`: adds requirements for crawler isolation and restricted privileges, an administrative listener unreachable from other containers, immutable references to third-party images and actions, update proposals compatible with the change history, and rehearsed upgrades of third-party services.
- `public-system-status`: adds a requirement that backend reads made for the status page are bounded independently of the number of visitors.

## Impact

- Compose: `compose.yaml` (networks `crawl` and `admin_ingress`, service membership, crawler restrictions, digests). The production and staging overlays inherit the topology. `deploy/compose.frontend.yaml` is unchanged and still joins the public listener network.
- Code: `internal/frontend` and `cmd/iwa-frontend` (bounded reads, two optional settings); `cmd/iwa` and `internal/backend/health` so the container health check reaches a listener bound by name. No public API or MCP contract change.
- CI and repository: the three workflows (action pins, derived image pulls, image build), new `.github/dependabot.yml`, a new adoption helper and its tests, `scripts/deployment_checks.py`, `Dockerfile`.
- Tests: the two integration helpers that start RustFS follow the upgraded tag.
- Documentation: environment and release operations, frontend guide, contributor guidance, `CHANGELOG.md`, `openspec/README.md`.
- Running installations: adopting the topology, the pins or the upgraded images recreates containers. That rollout is a separate, explicitly authorized step for each environment; repository work and disposable rehearsals do not touch any running stack.
- Host capacity: the Docker host used for development has about 2 GB of free disk. The Crawl4AI 0.9.6 image is about 6 GB, so its rehearsal and rollout need space freed first or another host; the rest of the change does not depend on it.

## Additional security review

The public process has the database bootstrap password and root object keys.
Separate public credentials, require an administrative password inside the
private network, and gate remote development access on the host filter.
**Breaking deployment change** — provision secrets, rerun admin migration
and prepare the private reader route before replacing listeners.
