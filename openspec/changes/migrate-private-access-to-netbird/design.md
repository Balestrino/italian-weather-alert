# Design

## Context

The public development listener publishes port 8080 on all host interfaces. The administrative port 8081 and standalone frontend port 8082 publish on loopback. Inside Compose, administration binds to its dedicated ingress alias. Keep these distinctions. The existing external URL validator in `internal/backend/config/config.go` requires a provider-specific suffix. The middleware in `internal/backoffice/admin.go` already separates local and external browser requests.

The active [public access draft](../define-toscana-alert-service/specs/public-alert-access/spec.md) names the former proxy. Align it with the [dashboard delta](specs/admin-dashboard/spec.md) during implementation. Preserve the existing [network isolation work](../harden-runtime-and-supply-chain/tasks.md) and its outstanding verification.

## Goals / Non-Goals

Keep a browser URL for private operators and a working SSH recovery route. Keep DNS, peer policy and TLS outside the application. Changing LAN access to the public API requires a separate consumer review. This plan leaves public bindings, data services and the [storage rollout](../bound-evidence-storage/tasks.md) untouched.

## Decisions

### One origin per environment

Use `AdminPrivateOrigin` in configuration, `PrivateOrigin` in the backoffice runtime and a shared validator. Parse and compare the entire serialized origin, including any non-default port. Accept a lowercase ASCII DNS name with valid labels, no trailing dot and no IP literals. Use the implicit HTTPS port for 443. Other ports must be canonical decimal in 1–65535. Reject even an empty path delimiter, query delimiter or fragment delimiter after the authority. Synthetic examples are `https://admin.example.test` and `https://admin.example.test:8443`.

Compare the request Host with that exact authority. Preserve the existing Origin, cross-site, local host, cache and framing checks. Treat forwarded headers as untrusted. Keep the environment variable scoped to admin. The empty default allows local operation while proxy work is pending. Removing the old setting is a configuration break. Compare the intended URL with resolved Compose and the running container privately to catch a silently ignored old key.

### Route selection

1. First verify [OpenSSH local forwarding](https://man.openbsd.org/ssh) over the VM's NetBird address from a separate operator workstation. Bind the workstation end to loopback. Use the existing OS SSH service and check effective per-user forwarding permissions. Keep an independent recovery session during cutover.
2. Prefer [NetBird private reverse proxy](https://docs.netbird.io/manage/reverse-proxy) only if the selected cluster supports Private, the service uses NetBird-Only Access for the operator group and the proxy can reach the loopback upstream. Preserve the original Host. A remote proxy's loopback belongs to that proxy. Verify the actual network namespace before selecting Direct Upstream.
3. Otherwise use a host-local HTTPS proxy bound only to the NetBird address, with an explicit operator policy, host filtering and a certificate trusted by operator devices. Verify renewal, IPv6 listeners and automatic HTTP redirects. If these conditions cannot be met, keep SSH access and leave HTTPS acceptance open. Never widen the administrative port or create a public proxy as a fallback.

Keep status and API documentation on separate origins from administration. Check the frontend and Scalar via their own routes or separate SSH forwards. The frontend continues to read the public API. Preserve the public MCP contract and existing trusted proxy settings.

### Cleanup scope

The initial tracked inventory contains 60 matching lines in 23 files. Repeat the inventory before and after the change. Include previous product names, network terminology, DNS suffixes including escaped forms, command examples, keys, identifiers, tests, current plans, archived checklists and changelog prose. Record the original search terms in the private migration worksheet. Use provider-neutral historical language without attributing old checks to NetBird. Preserve dates, task status, Git history, backups and private evidence. Check each active environment file separately without printing values. Use positive configuration and neutral identifier tests in CI so a denylist does not itself reintroduce the retired strings.

## Risks / Trade-offs

- A locally resolving peer name proves little about remote access. Require independent client checks with and without operator access.
- Broad peer rules may override the intended restriction. Review effective [NetBird access policies](https://docs.netbird.io/manage/access-control/manage-network-access) including overlapping groups. A trusted certificate alone does not establish authorization.
- A build from the latest checkout could activate unrelated unreleased changes. Compare against the deployed image and prepare an admin candidate compatible with the running schema. Stop if that requires a separate migration.

## Migration Plan

Complete the repository work and disposable tests independently of access to the NetBird console. Before an authorized development cutover, save the prior admin image reference, private settings and routing policy outside Git. Verify the SSH path. Recreate only admin through the environment wrapper, then enable the reviewed private route. Verify both positive and negative checks and compare unaffected service identities.

On unexpected access, certificate failure or loss of local operation, disable the new route immediately. Use SSH, clear the external origin and recreate only admin. If necessary restore the prior image with matching local-only settings. Confirm loopback health, private isolation and public behavior before closing the rollback. Keep staging and production inactive. Migrate their settings separately before any future activation.
