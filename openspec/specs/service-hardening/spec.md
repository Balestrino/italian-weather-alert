# service-hardening Specification

## Purpose

Defines the protective limits that keep anonymous use of the public service bounded, the integrity of third-party code served from the public origin, protected transport for provider credentials, and how vulnerabilities in the repository are reported and noticed.

## Requirements

### Requirement: Bounded storage of saved public views
The service SHALL keep no more than a configured number of unexpired saved public query views, initially 2,000. When saving a new view would exceed the bound, the service SHALL remove the oldest views first. A cursor or dataset version that refers to a removed view SHALL receive the same explicit expiry response as an expired view, never a different view's data or an empty successful result. Reaching the bound SHALL NOT cause a new query to be refused. The published view documentation SHALL state that a view can end before its announced expiry.

#### Scenario: The bound is reached by new queries
- **WHEN** the configured number of unexpired views already exists and an anonymous caller makes a new initial query
- **THEN** the query succeeds with its own saved view and the number of stored views does not exceed the bound

#### Scenario: A client continues a removed view
- **WHEN** a client presents a cursor or dataset version for a view removed to respect the bound
- **THEN** API and MCP report the view as expired and instruct the client to restart the query

#### Scenario: Load stays under the bound
- **WHEN** fewer views than the bound are created within one view lifetime
- **THEN** every view remains available until its announced expiry

### Requirement: Request budget partition by network
The anonymous request budget shared by API and MCP SHALL be partitioned by IPv4 address and by IPv6 /64 network. An IPv4-mapped IPv6 address SHALL count as its IPv4 address. The same partition SHALL apply to a forwarded client address accepted from a trusted proxy. The published limits SHALL state this rule.

#### Scenario: One IPv6 network uses many addresses
- **WHEN** requests arrive from different addresses inside the same IPv6 /64 network
- **THEN** they consume one shared budget and receive the limit response once it is exhausted

#### Scenario: Neighbouring IPv6 networks
- **WHEN** requests arrive from addresses in two different /64 networks
- **THEN** each network has its own budget

#### Scenario: IPv4 callers
- **WHEN** requests arrive from two different IPv4 addresses
- **THEN** each address keeps its own budget as before

### Requirement: Integrity of third-party documentation code
The public documentation page SHALL reference third-party executable code only at an exact version together with a subresource integrity digest. The page SHALL be served with a content security policy that permits script execution only from that pinned resource and the page's own initializer, and forbids framing by other origins. The OpenAPI contract and its schemas SHALL continue to be served locally, and the page SHALL keep a plain link to the contract that works when the third-party code is not loaded.

#### Scenario: The third-party file differs from the pinned digest
- **WHEN** the CDN returns content that does not match the published digest
- **THEN** the browser does not execute it and the page still offers the link to the OpenAPI contract

#### Scenario: A script is injected into the page
- **WHEN** a response for the documentation page is served
- **THEN** its content security policy excludes scripts other than the pinned bundle and the page initializer

#### Scenario: Normal use
- **WHEN** a visitor opens the documentation page with access to the CDN
- **THEN** the interactive reference renders the public operations without content security policy violations

### Requirement: Protected transport for provider credentials
Runtime configuration SHALL reject a chat, OCR or embedding endpoint that does not use HTTPS, unless the endpoint is explicitly declared local through the local adapter. The rejection SHALL occur at startup, name the offending setting and reveal neither the credential nor the endpoint address.

#### Scenario: A remote endpoint is configured over plain HTTP
- **WHEN** a remote adapter is configured with an `http://` endpoint
- **THEN** the runtime refuses to start and reports the setting as invalid

#### Scenario: A local endpoint over plain HTTP
- **WHEN** the local adapter is configured with an explicit `http://` endpoint and model
- **THEN** the configuration is accepted as before and no remote credential is read

### Requirement: Private vulnerability reporting and dependency alerts
The repository SHALL publish a security policy that names a private reporting channel and asks reporters not to disclose vulnerabilities in public issues. Alerts for known vulnerable dependencies SHALL be enabled for the repository, in addition to the scheduled reachable-vulnerability check. The default branch SHALL be protected from deletion and history rewriting.

#### Scenario: A researcher finds a vulnerability
- **WHEN** they look for how to report it
- **THEN** the repository's security policy directs them to a private channel that does not require a public issue

#### Scenario: A dependency receives a published advisory
- **WHEN** an advisory affects a dependency declared by the repository
- **THEN** the maintainers receive an alert without waiting for the weekly scheduled check
