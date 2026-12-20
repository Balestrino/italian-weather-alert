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
The administration port SHALL remain published only on loopback. Development operators SHALL use SSH forwarding over NetBird with the external origin empty. Any separately enabled private HTTPS route SHALL be restricted to the designated operator group. Public API, MCP, status and documentation surfaces SHALL NOT provide access to administration.

#### Scenario: Verify authorized and excluded clients
- **WHEN** operators test the SSH forward from an authorized workstation and attempt direct access from that workstation, an excluded peer and a device outside the private network
- **THEN** only the authorized peer can reach the dashboard, and the admin backend port is unavailable directly from all three devices

#### Scenario: Public routes stay separate
- **WHEN** a caller requests an administrative page or asset through the public listener or the status frontend
- **THEN** the caller receives HTTP 404 and no administrative operation is available through MCP

#### Scenario: Private proxy unavailable
- **WHEN** the private HTTPS route is disabled or fails
- **THEN** an authorized operator can still reach the local administration port through SSH without publishing an alternate remote listener

### Requirement: Development listener isolation
The development host SHALL permit local access and restrict incoming connections to the shared public port to the two approved reader IPv4 addresses on the NetBird interface targeting the server mesh IPv4. The host filter SHALL precede Docker port translation. The application SHALL retain the existing API, documentation and MCP routes.

#### Scenario: Reader checks a municipality
- **WHEN** an authorized reader requests the Calcinaia situation on the development API
- **THEN** the connectivity check verifies readiness, the expected ISTAT code, source summaries and metadata, and a 404 for the administrative endpoint without asserting alert freshness

#### Scenario: Other ingress is denied
- **WHEN** the connection arrives via the LAN, another peer, IPv6 or an unauthorized destination address on the host
- **THEN** the development public port is inaccessible while loopback and internal frontend access remain usable
