## ADDED Requirements

### Requirement: Explicit private HTTPS origin
The admin service SHALL accept at most one optional private origin per environment through `IWA_ADMIN_PRIVATE_ORIGIN`. It SHALL be a canonical HTTPS origin with one exact lowercase DNS hostname and an optional non-default port. The service SHALL reject invalid nonempty settings at startup and identify the key without logging the value. No domain suffix or forwarded header SHALL confer access.

#### Scenario: Local access only
- **WHEN** the setting is unset or empty
- **THEN** loopback access including an SSH tunnel remains available and requests using external hosts are rejected

#### Scenario: Invalid origin
- **WHEN** the value includes a wildcard, an IP literal, whitespace, credentials, a path, query, fragment, invalid port, multiple origins or a scheme other than HTTPS
- **THEN** the admin service refuses to start without disclosing the supplied value

#### Scenario: Authorized private browser
- **WHEN** an authorized operator uses the configured host and port through private HTTPS
- **THEN** navigation without an Origin header and requests with one matching Origin can reach the same dashboard pages, assets and JSON handlers as local operators

#### Scenario: Mismatched browser context
- **WHEN** the external authority differs, the Origin is foreign, opaque or repeated, or the browser marks the request as cross-site
- **THEN** the admin boundary returns HTTP 403 before any action runs, including when forwarded headers claim a matching host or scheme

### Requirement: Private route isolation and recovery
The administration port SHALL remain published only on loopback. Direct remote HTTPS access SHALL be restricted to the designated operator group over NetBird. The installation SHALL retain a separate SSH forwarding path for operators. Public API, MCP, status and documentation surfaces SHALL NOT provide access to administration.

#### Scenario: Verify authorized and excluded clients
- **WHEN** operators check the private URL from an authorized peer, an excluded peer and a device outside the private network
- **THEN** only the authorized peer can reach the dashboard, and the admin backend port is unavailable directly from all three devices

#### Scenario: Public routes stay separate
- **WHEN** a caller requests an administrative page or asset through the public listener or the status frontend
- **THEN** the caller receives HTTP 404 and no administrative operation is available through MCP

#### Scenario: Private proxy unavailable
- **WHEN** the private HTTPS route is disabled or fails
- **THEN** an authorized operator can still reach the local administration port through SSH without publishing an alternate remote listener
