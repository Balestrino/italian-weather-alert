# Spec Delta

## ADDED Requirements

### Requirement: Crawler isolation from data and administration
The crawler service SHALL share a network only with the services that call it and SHALL NOT be attached to the network that carries the database and the object store. The crawler SHALL run without added Linux capabilities, without the ability to gain privileges and with a bounded number of processes. A restriction that prevents a real crawl from succeeding SHALL be left out and recorded with the reason, rather than applied unverified. Operator documentation SHALL state what the crawler can still reach.

#### Scenario: The crawler tries to reach the data services
- **WHEN** a process in the crawler container tries to resolve or connect to the database or the object store
- **THEN** the attempt fails because no network connects them

#### Scenario: Ordinary collection
- **WHEN** a worker or the administrative service requests a crawl of a configured source page
- **THEN** the crawl succeeds under the applied restrictions and readiness still reports the crawler

#### Scenario: A restriction breaks crawling
- **WHEN** a candidate restriction makes a real crawl fail during verification
- **THEN** that restriction is not applied and the documentation records which one and why

### Requirement: Administrative listener unreachable from other containers
In a container deployment the administrative listener SHALL accept connections only through its own ingress network, which no other service joins. Authenticated requests that reach it through the published port SHALL keep working as before, including the configured private external origin. Outside containers the loopback-only rule SHALL continue to apply unchanged.

#### Scenario: A neighbouring container forges a local request
- **WHEN** a container on any network shared with the administrative service connects to the administrative port with a loopback Host header
- **THEN** the connection is not accepted

#### Scenario: The operator uses the published port
- **WHEN** an authenticated operator opens the administrative interface through the loopback port mapping or the configured private origin
- **THEN** the interface responds as before

#### Scenario: Container health check
- **WHEN** the container runtime runs the administrative service's own health check
- **THEN** it reaches the listener and reports its readiness

### Requirement: Immutable references to third-party images and actions
Every third-party container image used by the Compose files, the application image build and the CI workflows SHALL be referenced by content digest, and every third-party workflow action by commit, with the human-readable version kept beside the reference. Integration tests MAY name images by tag, provided an automated check confirms those tags equal the pinned references and CI obtains the images through the pinned references. The check SHALL fail when a reference loses its pin or a test names a different version.

#### Scenario: A tag is moved upstream
- **WHEN** a registry tag used by the project starts pointing to different content
- **THEN** builds, CI and newly created containers keep using the pinned content until the pin is changed in the repository

#### Scenario: A reference is added without a pin
- **WHEN** a commit introduces an image by tag only or an action by tag only
- **THEN** the repository check fails and names the reference

#### Scenario: A test image differs from the pinned one
- **WHEN** an integration test names an image version different from the pinned reference
- **THEN** the repository check fails before the tests run in CI

### Requirement: Update proposals compatible with the change history
The repository SHALL receive grouped, scheduled update proposals for Go modules, workflow actions and container images. The per-commit changelog rule SHALL NOT be relaxed for automated authors: a proposal SHALL reach the default branch only as a commit that carries a dated changelog entry, and a maintainer SHALL be able to produce that commit with one documented command. CI SHALL build the application image for a proposal that changes it.

#### Scenario: A proposal is adopted
- **WHEN** a maintainer adopts an update proposal with the documented command
- **THEN** the default branch receives one commit containing the update and a dated changelog entry, and the changelog check accepts it

#### Scenario: A proposal is merged unchanged
- **WHEN** an automated proposal commit without a changelog entry is checked by CI
- **THEN** the changelog check fails and identifies the commit

#### Scenario: A base image update breaks the build
- **WHEN** a proposal changes a base image and the application image no longer builds
- **THEN** CI reports the build failure on the proposal

### Requirement: Rehearsed upgrades of third-party services
A new version of PostgreSQL, the object store or the crawler SHALL be rehearsed on disposable resources before any installation adopts it. The object store rehearsal SHALL start from data written by the version in use and confirm that retained originals remain readable and unchanged after the upgrade. The crawler rehearsal SHALL confirm that a real crawl through the application's client returns a recognized page. Operator documentation SHALL state the rollback for each service, including when returning to the previous image is not sufficient. A rehearsal that cannot be run SHALL leave the upgrade unadopted.

#### Scenario: PostgreSQL patch upgrade preserves stored data
- **WHEN** a candidate patch release starts on a disposable volume initialized by the previous release of the same major version
- **THEN** a previously committed row remains readable and a new row can be inserted and read

#### Scenario: Object store upgrade preserves originals
- **WHEN** the new object store version starts on data written by the version in use
- **THEN** every previously stored object is returned with identical content and new objects can be stored and read

#### Scenario: Crawler upgrade keeps the client contract
- **WHEN** the application's crawler client requests a page from the new crawler version
- **THEN** it receives a successful result with the page content, status and links it recognizes

#### Scenario: A rehearsal cannot run
- **WHEN** the resources needed for a rehearsal are not available
- **THEN** the pinned version stays unchanged and the missing prerequisite is recorded

### Requirement: Separate public service credentials
The public process SHALL use a dedicated database login with explicit read
grants and INSERT and DELETE only for saved views. It SHALL receive no root
object keys.

#### Scenario: Copies disabled
- **WHEN** public copies are disabled
- **THEN** no object credentials are mounted in public

#### Scenario: Copies enabled
- **WHEN** public copies are enabled
- **THEN** the operator provisions a separate read identity limited to retained objects

### Requirement: Private listener protection
The administrative listener SHALL require a file-backed password for all
routes except exact health probes, in addition to browser origin restrictions.
Development SHALL publish on loopback with an optional filtered mesh relay.

#### Scenario: Missing credentials
- **WHEN** a local browser requests the dashboard without credentials
- **THEN** it receives a challenge before any handler runs

#### Scenario: Filter installation fails
- **WHEN** the development host cannot load the reader firewall
- **THEN** the private relay socket cannot start and loopback stays usable
