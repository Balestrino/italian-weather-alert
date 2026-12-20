# Evidence storage

## Purpose

Help operators control disk growth while preserving original bytes, provenance and access to evidence that remains in use.

## ADDED Requirements

### Requirement: Read-only retention preview

An administrator SHALL be able to preview cleanup for one environment without changing persistent state or contacting object storage. The preview SHALL report the evaluation time, policy revision, expired and protected versions by reason, eligible versions, pending retries, unique eligible objects and their original byte count. Execution SHALL recalculate eligibility with the same rules.

#### Scenario: Two versions share an object
- **WHEN** only one version is eligible for deletion
- **THEN** the preview excludes the shared object from reclaimable bytes and records no run or deletion attempt

#### Scenario: Protection added after preview
- **WHEN** a dependency appears between preview and execution
- **THEN** execution retains the newly protected evidence and reports the actual outcome

### Requirement: Dependency-safe expiration

Cleanup SHALL respect the configured calendar duration from first acquisition, explicit protections, ongoing or unresolved measures and transitive evidence dependencies. It SHALL preserve versions referenced by observation reviews, regional projections and retained diagnostic comparisons. Any unhandled dependency SHALL abort the affected transaction before object deletion.

#### Scenario: Review and projection share old evidence
- **WHEN** one expired version supports both a review and regional projections and an unrelated expired version has no dependents
- **THEN** cleanup retains the first version and its dependencies and can expire the unrelated one

#### Scenario: Surviving version reuses earlier results
- **WHEN** a version outside this batch depends on earlier OCR, segment, interpretation, verification or act evidence
- **THEN** cleanup retains every required ancestor and its original resources

### Requirement: Controlled maintenance

Scheduled cleanup SHALL default to disabled and be independently selectable per environment. It SHALL limit work per run, prevent overlapping maintenance, record outcomes and retry failed deletions only while the object remains unreferenced. It SHALL leave acquisition, inference, backup and publication settings unchanged.

#### Scenario: Failed deletion followed by reacquisition
- **WHEN** a pending object is retained again before a retry
- **THEN** the retry preserves the object, clears the obsolete request and records the reason

#### Scenario: Interrupted run
- **WHEN** cleanup stops after database commit and before object removal
- **THEN** a subsequent run can finish pending work without repeating committed deletions or losing evidence

### Requirement: Lossless storage of originals

The service SHALL read both existing raw objects and explicitly marked gzip objects. It SHALL store eligible HTML and JSON compressed only when enabled and smaller. Every read SHALL enforce size limits and verify the original length and SHA-256. Encoding SHALL preserve object identity, version history, public results and backup contents.

#### Scenario: Mixed archive
- **WHEN** a raw PDF, a raw HTML page and a compressed JSON resource are read, backed up and restored
- **THEN** each yields its exact original bytes and the same evidence references

#### Scenario: Invalid representation
- **WHEN** an encoding is unknown or a body is truncated, exceeds its bound or fails integrity verification
- **THEN** the read fails without returning partial evidence or silently replacing the object

### Requirement: Reversible migration

Historical conversion SHALL support preview, bounded batches, interruption, resumption and reversal. It SHALL verify each replacement by reading it back, preserve a recovery path until verification and leave acquisition timestamps unchanged.

#### Scenario: Conversion interrupted
- **WHEN** an operator resumes after a replacement was published but its completion was not recorded
- **THEN** the tool checks the live representation, recovers or verifies it and avoids a second compression layer

#### Scenario: Return to a raw-only deployment
- **WHEN** a rollback requires a reader without compression support
- **THEN** operators can restore raw objects and verify that no encoded originals remain before switching readers

### Requirement: Capacity reporting

Operators SHALL be able to compare available host space, volume usage, original bytes, stored payload bytes, pending deletions and growth over complete days. Reports SHALL distinguish estimates from measurements and omit credentials, URLs and document bodies.

#### Scenario: Incomplete observations
- **WHEN** stored sizes or daily samples are missing
- **THEN** the report marks the missing measurements unavailable and makes no unsupported forecast
