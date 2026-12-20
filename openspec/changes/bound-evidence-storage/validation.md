# Repository verification

The following checks use synthetic documents and disposable services. They establish the behavior of this checkout. Deployment and capacity measurements on an operating installation belong to section 6 of the [checklist](tasks.md).

## Retention

The initial synthetic fixture reproduced PostgreSQL error 23503 with a review and a regional projection pointing to an expired version. The failed transaction left both stored objects intact. With the shared selector, the referenced version survives, two unrelated versions expire, and only the unshared object is removed. An unrecognized foreign key still causes rollback.

The integration tests also cover holds added after preview, calendar boundaries, open measures and phases, independent OCR, checkpoint and interpretation dependencies, verification receipts and act evidence. A paused acquisition holds the evidence guard through reference commit. A failed deletion followed by reacquisition records cancellation. The retry test leaves the 1,001st pending object for the next run.

## Encoding and recovery

The synthetic page benchmark uses the same 136,924-byte HTML fixture for 500 iterations per process. CPU is process user plus system time divided by iterations. Peak RSS includes the Go runtime. The p95 times cover encoding and verified decoding in memory. Measured values are illustrative and depend on the machine and other work.

| Mode | Stored bytes | CPU per iteration | Peak RSS | Encode p95 | Decode p95 |
| --- | ---: | ---: | ---: | ---: | ---: |
| Raw | 136,924 | 0.75 ms | 18.6 MiB | <0.001 ms | 1.17 ms |
| Gzip 1 | 25,498 | 3.32 ms | 17.5 MiB | 1.98 ms | 2.88 ms |
| Gzip 6 | 24,389 | 4.89 ms | 19.7 MiB | 4.63 ms | 2.60 ms |

Gzip 6 reduced this fixture by 82.2%. Gzip 1 used less CPU. The initial setting prioritizes storage. Worker throughput, RustFS metadata costs, free space and actual performance under collection load still require separate observations.

The backup test stages and recovers a compressed page alongside raw originals, restores the PostgreSQL dump and copies the original objects into a separate RustFS bucket. It compares all manifest hashes and lengths, exact bytes, version IDs, hashes and acquisition times. Conversion tests exercise interruptions before and after the write, a missing object, low space, pending deletion, repeated execution and return to raw storage. The API/MCP comparison and exact retained-copy endpoint tests exercise transport contracts separately with fixtures.

## Reproduction

Run from the checkout with PostgreSQL and RustFS test images already present. The native smoke check uses an isolated working copy with a compiled binary and synthetic secrets. Never point it at operational secret files.

```sh
go test -race ./...
go test -tags=integration -p 2 ./internal/backend/{domain,documents,backups,acts}
go test -tags=integration -run TestCarryForwardEquivalentInterpretations ./internal/backend/publicquery
go test -run '^$' -bench BenchmarkOriginalEncoding -benchmem -benchtime=500x ./internal/backend/documents
go vet -tags=integration ./cmd/iwa ./internal/backend/{documents,config,domain,backups}
python3 -m unittest discover -s scripts
python3 scripts/check-deployment-config.py
systemd-analyze verify deploy/iwa-retention@.service deploy/iwa-retention@.timer
openspec validate bound-evidence-storage --strict
```

The packaged backup worker and RustFS upgrade rehearsals have their own opt-in image prerequisites. The checks above use the application backup code directly and a single RustFS version. The [operating procedure](../../../docs/operations/evidence-storage.md) describes deployment, monitoring and recovery.
