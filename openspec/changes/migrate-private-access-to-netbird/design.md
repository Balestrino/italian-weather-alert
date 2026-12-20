# Design

## Context

The original development deployment published port 8080 on all host interfaces.
The [security revision](../harden-runtime-and-supply-chain/design.md#revised-access-controls)
moves the Docker mapping to loopback and direct mesh readers to a filtered socket. The administrative port 8081 and standalone frontend port 8082 publish on loopback. Inside Compose, administration binds to its dedicated ingress alias. Keep these distinctions. The existing external URL validator in `internal/backend/config/config.go` requires a provider-specific suffix. The middleware in `internal/backoffice/admin.go` already separates local and external browser requests.

The active [public access draft](../define-toscana-alert-service/specs/public-alert-access/spec.md) names the former proxy. Align it with the [dashboard delta](specs/admin-dashboard/spec.md) during implementation. Preserve the existing [network isolation work](../harden-runtime-and-supply-chain/tasks.md) and its outstanding verification.

## Goals / Non-Goals

Use the existing mesh for two API readers and SSH for operators. The development consumer review permits local use and the two designated readers only. Keep the port mapping, data services and [storage rollout](../bound-evidence-storage/tasks.md) unchanged.

## Decisions

### One origin per environment

Use `AdminPrivateOrigin` in configuration, `PrivateOrigin` in the backoffice runtime and a shared validator. Parse and compare the entire serialized origin, including any non-default port. Accept a lowercase ASCII DNS name with valid labels, no trailing dot and no IP literals. Use the implicit HTTPS port for 443. Other ports must be canonical decimal in 1–65535. Reject even an empty path delimiter, query delimiter or fragment delimiter after the authority. Synthetic examples are `https://admin.example.test` and `https://admin.example.test:8443`.

Compare the request Host with that exact authority. Preserve the existing Origin, cross-site, local host, cache and framing checks. Treat forwarded headers as untrusted. Keep the environment variable scoped to admin. The empty default allows local operation without requiring a proxy. Removing the old setting is a configuration break. Compare the intended URL with resolved Compose and the running container privately to catch a silently ignored old key.

### Route selection

For the development dashboard use [OpenSSH local forwarding](https://man.openbsd.org/ssh)
over NetBird with loopback at both ends and an empty external origin. Check
the actual SSH account and tunnel from a separate operator workstation
as a separate operator acceptance check. The local-only admin update may
proceed after loopback and disposable SSH checks. Keep status and API
documentation on separate origins. A future private HTTPS route would require separate review of
operator access, Host preservation, upstream reachability and trusted TLS.

Use the VM peer name or mesh IPv4 for direct reads. Restrict ingress to
the selected pair of reader IPv4 addresses on the mesh interface, targeting
the VM mesh address and the development API port. Apply the dedicated
nftables table before Docker destination translation. Reject other incoming
traffic to the host port including LAN and IPv6. Preserve loopback, internal
Compose connections and unrelated services. Review both the host filter
and NetBird policy on address changes. Test the effective policy from the
actual clients. The application cannot distinguish peers by DNS alone.

The shared port grants access to the entire public API, MCP and documentation.
The Calcinaia check verifies connectivity and response shape. It does not
change any territorial selection, collector or publication policy.

### Status page latency

Bound shared readiness reads at four seconds and coverage at twelve seconds.
The sequential page deadline allows an extra second for scheduling. Keep
the existing shared read cache, cursor rate limit and 2 MiB maximum. Verify
the frontend separately on loopback before updating its standalone project.

### Cleanup scope

The initial tracked inventory contains 60 matching lines in 23 files. Repeat the inventory before and after the change. Include previous product names, network terminology, DNS suffixes including escaped forms, command examples, keys, identifiers, tests, current plans, archived checklists and changelog prose. Record the original search terms in the private migration worksheet. Use provider-neutral historical language without attributing old checks to NetBird. Preserve dates, task status, Git history, backups and private evidence. Check each active environment file separately without printing values. Use positive configuration and neutral identifier tests in CI so a denylist does not itself reintroduce the retired strings.

## Risks / Trade-offs

- A locally resolving peer name proves little about remote access. Require independent client checks with and without operator access.
- Broad peer rules may override the intended restriction. Review effective [NetBird access policies](https://docs.netbird.io/manage/access-control/manage-network-access) including overlapping groups. Confirm source addresses independently. Verify the table after boot because Docker can start if filter loading fails.
- A build from the latest checkout could activate unrelated unreleased changes. Compare against the deployed image and prepare an admin candidate compatible with the running schema. Stop if that requires a separate migration.

## Migration Plan

Save previous settings and service identities privately. Rehearse the host
filter with synthetic peers. Install the reviewed table independently of
the admin upgrade. Verify local access, denied ingress and unchanged
containers. Restore the last restrictive rules on failure. Suspend remote
acceptance until both intended readers pass and other peers are denied.

For admin, save the previous image and private settings. Verify local
recovery before recreating only admin through the environment wrapper.
Keep the workstation test open until an operator verifies it. On failure, keep the external origin blank and restore the compatible image.
Check local health, public separation and unaffected service identities.
Keep staging and production inactive.
