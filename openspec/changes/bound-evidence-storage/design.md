# Storage design and rollout

## Context

[The proposal](proposal.md) covers the motivation. In the current checkout, `documents.S3` stores raw bytes under a key derived from their SHA-256. Reads verify the original size and digest. Application backups read through this interface. The cleanup in `internal/backend/domain/retention.go` commits database changes before draining an object queue. The admin CLI exposes a one-shot cleanup with a 15-minute timeout.

Observation reviews, regional projections and diagnostic comparisons reference retained versions. The current candidate query does not explicitly exclude all of them. A foreign key could abort an entire cleanup. Reproduce this on a disposable database before diagnosing a failed live run.

## Goals / Non-Goals

Preserve the exact acquisition, logical object key, original size, timestamps and interpretation history. Respect the current three-calendar-month default, including month-end clamping in UTC and exceptions for unresolved measures. Keep scheduled work independently selectable in each environment.

Exclude changes to source polling, HTML normalization, public access, job archival, interpretation reuse and automatic pruning of host files. Reassess database growth and local archives separately after measuring the first rollout. A RustFS version upgrade belongs to [runtime hardening](../harden-runtime-and-supply-chain/tasks.md).

## Decisions

### 1. Measure before writing

Add admin-only `retention-cleanup --dry-run` and update CLI argument validation. Use one read-only, consistent PostgreSQL snapshot and a shared selection query for preview and execution. Report policy, UTC cutoff calculation, expired total, unique protected count, overlapping reasons, selected batch, backlog and distinct orphan candidates. Count a hash once only when all references are selected. Keep pending retries separate. Preview never drains that queue or opens RustFS.

Collect host capacity and volume sizes separately from a bounded storage inventory. Compare complete UTC days over 7 and 30 days where available. Record original bytes, stored payload bytes, net volume growth and filesystem availability separately. Object metadata, temporary copies and unrelated host writes affect actual disk usage. Forecast only from positive measured net growth with adequate samples. Flag sustained use above the [70% review threshold](../../../docs/operations/releases.md). A warning never authorizes deletion.

### 2. Protect evidence before limiting work

Audit incoming foreign keys, triggers and logical dependencies on versions, documents and runs. Seed protection with explicit holds, ongoing measures and phases, retained reviews, projections and diagnostic references. Traverse OCR, segment, interpretation, verification and act dependencies from every survivor. Keep projection references conservatively until a separate reviewed lifecycle exists. Report their retained volume.

Select oldest eligible versions deterministically. Treat deferred versions as survivors and recompute dependencies for the batch. Ensure a dependent can expire before its parent and avoid starving later work behind an ineligible prefix. Report groups that cannot fit a batch. Keep database deletion, the run record and orphan enqueueing atomic. An unexpected constraint failure rolls back the transaction. Never bypass triggers or broaden cascades to force progress.

Reuse the evidence guard with a consistent lock order across acquisition finalization, recovery, backup, cleanup and conversion. Cover object creation through reference commit and recheck pending hashes under exclusion before deletion. A reacquired hash cancels its pending request. Extend the attempt audit with a distinct cancellation outcome via an additive migration. Test races and process death after deletion but before acknowledgement.

### 3. Encode each object independently

Use Go gzip level 6 as the initial candidate. Compare level 1 on representative synthetic pages for CPU and latency. Write compressed HTML and JSON only when smaller. Leave other formats raw. Use versioned custom object metadata on the same S3 key. Avoid HTTP content decoding and magic-byte detection. Absent metadata means legacy raw. Fetch metadata and body from the same representation. Fail on unknown formats, excessive input, invalid streams, trailing data, size mismatch or digest mismatch. Bound encoded input and decoded output before allocation.

Pass the media type from retention into writes. Identical bytes under different media types still share one object. Keep `retained_objects.byte_size` and the backup manifest in original bytes. Verify all consumers including restore tools before enabling writes. Normalizing away markup would lose original bytes. Cross-version deltas would couple recovery to the survival of earlier versions.

### 4. Convert surviving objects in batches

Preview eligible hashes and skip pending deletions. Use a private, durable per-environment journal with a bounded working set. Save a verified recovery copy before replacing each key through S3, then read the replacement back and validate its decoded bytes. Release the temporary copy only after verification. Reconcile interrupted entries against the current object under the maintenance lock before resuming either direction. Stop on integrity failure, insufficient headroom or an unexpected representation. Account for temporary and superseded object versions in the capacity check. Never edit RustFS volume files directly.

## Risks / Trade-offs

- Large batches can block collection and backups. Bound versions, object attempts and elapsed time, release locks between batches and monitor the oldest pending deletion.
- Protected history can outgrow the disk. Compare daily arrivals and expirations by byte count and escalate persistent growth for a capacity decision.
- Compression can increase CPU and read latency. Measure write and read p95, worker throughput and peak memory against an identical raw replay.
- A running backup container alone gives no recovery guarantee. Verify a fresh off-host recovery point and rehearse isolated restore using the [recovery procedure](../../../docs/operations/pbs-recovery.md) before live mutations.

## Implementation and verification

See the [synthetic test results](validation.md) and [operating procedure](../../../docs/operations/evidence-storage.md). A transaction can expire up to 500 versions and a cleanup call can attempt 1,000 pending objects. The daily wrapper checks the preview first and allows up to four calls with a time budget for starting the next batch. It releases the database guard between calls.

The conversion journal holds one recovery copy in PostgreSQL under a foreign key to the logical object. Each page covers up to 250 objects or 64 MiB of originals. The operator wrapper measures both data filesystems before writes. The converter reserves headroom, requires an unversioned bucket and will not reverse format while its own compression flag is enabled.

## Migration Plan

1. Verify deployed image and schema compatibility. Capture a baseline privately and reproduce reference conflicts on synthetic PostgreSQL and RustFS fixtures.
2. Deploy preview and compatible readers with compression and scheduling disabled. Compare preview with isolated execution at a fixed time. Rehearse restore and failure recovery.
3. After environment-specific authorization, run a small cleanup and verify retained evidence and queue outcomes. Enable compressed new writes separately. Roll back writes by disabling encoding while retaining compatible readers.
4. Convert remaining originals in resumable batches after measuring free capacity. For a raw-only rollback, pause maintenance and compressed writes, reverse conversion and verify the inventory before downgrading readers. Recover expired evidence only through a consistent restore.
5. Offer a daily opt-in host timer invoking the environment wrapper with the admin role. Skip overlapping runs and surface failures or stale success timestamps. Pause by disabling the timer. Verify two cycles and compare seven complete days against baseline, then review the 30-day trend. Count savings on surviving objects only.
