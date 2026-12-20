# Implementation checklist

Use synthetic fixtures and disposable services for sections 1–5. Keep live evidence private. Section 6 covers separate, authorized operational work per environment.

## 1. P0 — Establish a baseline

- [ ] 1.1 Add a capacity report for host, volumes, original bytes and stored payloads. Test shared objects, missing measurements, redaction, the 70% threshold and 7/30-day calculations.
- [ ] 1.2 Inventory retention dependencies and reproduce the current behavior with an expired version referenced by both a review and a regional projection. Verify a failed transaction leaves objects untouched.
- [ ] 1.3 Add admin-only `retention-cleanup --dry-run` with a shared selector. Verify role checks, zero persistent changes, zero storage calls and unique byte counts with shared resources and pending retries.

## 2. P0 — Repair retention

- [ ] 2.1 Protect review, projection and diagnostic references before traversing dependencies. Verify unrelated expired evidence can be removed while all protected originals remain readable.
- [ ] 2.2 Cover calendar boundaries, explicit holds, ongoing measures, phases, OCR, checkpoints, interpretation reuse, verification and acts. Compare preview and execution at a fixed instant and test a new hold after preview.
- [ ] 2.3 Bound database batches and object retries separately. Test progress with a deferred dependent, an oversized group, a timeout and an interrupted deletion.
- [ ] 2.4 Coordinate acquisition, recovery, backup and maintenance. Add audited cancellation of obsolete retries and verify a concurrent reacquisition survives with its exact digest.

## 3. P1 — Reduce new storage growth

- [ ] 3.1 Implement bounded raw and gzip reads with explicit metadata. Test raw gzip-like bytes, malformed or oversized bodies, unknown formats, trailing bytes and digest failures.
- [ ] 3.2 Gate compressed writes by environment, media type and actual size reduction. Benchmark raw and gzip levels 1 and 6 on identical synthetic inputs and record size, CPU, peak memory and p95 latency.
- [ ] 3.3 Verify mixed-format acquisition, recovery, API/MCP evidence, backup and isolated restore. Compare every original digest, length, version identity and timestamp before and after.

## 4. P1 — Migrate surviving originals

- [ ] 4.1 Add migration preview, capacity checks and bounded forward and reverse batches. Verify pending deletions are skipped and low space stops replacement.
- [ ] 4.2 Journal per-object recovery and verify readback. Inject interruptions before replacement, after replacement and before acknowledgement. Confirm resumption, rollback and idempotent reruns.

## 5. P1 — Prepare operations

- [ ] 5.1 Provide an opt-in daily timer through the environment wrapper. Verify default exclusion, overlap prevention, safe failure reporting and detection of a missed run without activating live workers.
- [ ] 5.2 Document backup prerequisites, rollout, pause and rollback. Rehearse cleanup, mixed-format restore and a return to raw-only readers on disposable services.
- [ ] 5.3 Run affected Go tests, race checks and disposable integration suites. Record results, update the progress table and changelog, and run `openspec validate bound-evidence-storage --strict`.

## 6. Authorized rollout and measurement

- [ ] 6.1 Verify the deployed images and schema, recent off-host backup and isolated restore. Record the private baseline, recovery point and available space before live changes.
- [ ] 6.2 Deploy compatible readers with writes and scheduling disabled. Run a fresh preview and a bounded cleanup, then reconcile retained evidence, actual freed space and pending retries.
- [ ] 6.3 Enable compression for new originals. Verify live readback and worker throughput before converting surviving historical objects in batches. Stop on any integrity mismatch.
- [ ] 6.4 Enable the daily timer and verify two successful cycles, no unresolved deletion errors and unchanged collection controls.
- [ ] 6.5 Compare seven complete days and the subsequent 30-day trend against baseline. Report measured disk use, new stored bytes, expired bytes and backlog separately. If growth persists, rank HTML churn, database history and local archives for follow-up.
