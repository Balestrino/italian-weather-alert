# Migrate private access to NetBird

## Why

The administrative service accepts one remote HTTPS origin tied to a previous provider's DNS suffix. A NetBird peer name alone cannot satisfy that check or route a browser to a loopback port. Operators need a private browser route, a tested fallback and an application contract independent of DNS providers.

## What Changes

- **BREAKING** Replace the provider-specific setting and Go identifiers with one optional `IWA_ADMIN_PRIVATE_ORIGIN`. A blank value keeps local and SSH access. Retire the old key without an alias.
- Preserve the local listener, dedicated ingress, browser protections and public API/MCP separation. Use OpenSSH forwarding over NetBird for the development dashboard. Private HTTPS remains optional.
- Document distinct paths for the status frontend and public documentation. Keep the development port mapping and restrict incoming traffic to the two authorized NetBird readers with a host filter. Keep local access.
- Remove legacy provider references from the current checkout, including tests, examples, archived plans and changelog prose. Migrate private environment settings separately. Preserve dates, historical meaning, Git history and private recovery records.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `admin-dashboard` gains an explicit private origin contract and remote access acceptance criteria. Reconcile the overlapping draft in `define-toscana-alert-service` during implementation.
- `public-system-status` separates the short readiness check from the slower coverage query so the SSH status page can display both results.

## Impact

The change touches Go configuration, admin middleware, runtime wiring, tests, Compose, deployment checks, operator guides and OpenSpec. Operators manage DNS, access policies and host packet filtering outside the application. No database or object migrations, storage rollout, collector changes, staging activation or production release are included.
