package domain

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed retention_schema.sql
var retentionSchema string

func MigrateRetention(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(730021)"); err != nil {
		return err
	}
	for _, migration := range []struct{ name, body string }{
		{"018_retention", retentionSchema},
		{"storage_retention_cancellation", cancellationSchema},
		{"storage_conversion_journal", journalSchema},
	} {
		hash := sha256.Sum256([]byte(migration.body))
		checksum := hex.EncodeToString(hash[:])
		var previous string
		err = tx.QueryRow(ctx, "SELECT checksum FROM iwa_migrations WHERE name=$1", migration.name).Scan(&previous)
		if err == nil {
			if previous != checksum {
				return errors.New("retention migration checksum mismatch")
			}
			continue
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if _, err = tx.Exec(ctx, migration.body); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, "INSERT INTO iwa_migrations(name,checksum) VALUES($1,$2)", migration.name, checksum); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// PostgreSQL names the two inline checks deterministically in 018_retention.
const cancellationSchema = `
 CREATE INDEX retention_attempt_retry ON retention_object_deletion_attempts(hash,attempted_at);
 ALTER TABLE retention_object_deletion_attempts
 DROP CONSTRAINT retention_object_deletion_attempts_outcome_check,
 ADD CONSTRAINT retention_object_deletion_attempts_outcome_check CHECK(outcome IN ('deleted','failed','cancelled'));
`

// Only one original can be in flight per environment. The FK also stops
// cleanup from abandoning an interrupted conversion.
const journalSchema = `
 CREATE INDEX retained_resource_object_refs ON retained_resources(object_hash,version_id) WHERE object_hash IS NOT NULL;
 CREATE TABLE storage_conversion_journal (
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton),
 hash text NOT NULL REFERENCES retained_objects(hash),
 original bytea NOT NULL CHECK(octet_length(original)<=33554432),
 target text NOT NULL CHECK(target IN ('gzip','raw')),
 started_at timestamptz NOT NULL DEFAULT clock_timestamp()
 )`
