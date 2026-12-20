package documents

import (
	"context"
	"errors"
	"strings"

	"github.com/Balestrino/italian-weather-alert/internal/backend/evidenceguard"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
)

const conversionBytes = int64(64 << 20)
const conversionObjects = 250

// Inventory reports payload bytes across the bucket prefix separately from
// registered originals. Bucket listings can include pending deletion retries.
type Inventory struct {
	OriginalBytes, Objects, PendingRetries int64
	StoredBytes, StoredObjects             int64
}

func (s *S3) Inventory(ctx context.Context, pool *pgxpool.Pool) (Inventory, error) {
	var inv Inventory
	err := pool.QueryRow(ctx, `SELECT coalesce(sum(byte_size),0),count(*),(SELECT count(*) FROM retention_pending_objects) FROM retained_objects`).Scan(&inv.OriginalBytes, &inv.Objects, &inv.PendingRetries)
	if err != nil {
		return Inventory{}, err
	}
	for item := range s.client.ListObjects(ctx, s.bucket, minio.ListObjectsOptions{Prefix: "sha256/", Recursive: true}) {
		if item.Err != nil {
			return Inventory{}, ErrStorage
		}
		inv.StoredObjects++
		inv.StoredBytes += item.Size
	}
	return inv, ctx.Err()
}

type Conversion struct {
	Target                                 string
	Preview, Done                          bool
	Next                                   string
	Scanned, Changes                       int
	OriginalBytes, BeforeBytes, AfterBytes int64
	Resumed                                bool
}

type conversionItem struct {
	hash     string
	size     int64
	eligible bool
}

// Convert processes one page. Resume by supplying Next, or revisit a page
// after any error. Already verified representations are never recompressed.
func (s *S3) Convert(ctx context.Context, pool *pgxpool.Pool, mode, after string, free int64) (Conversion, error) {
	p := Conversion{Target: strings.TrimPrefix(mode, "preview-"), Preview: strings.HasPrefix(mode, "preview-")}
	if p.Target != "gzip" && p.Target != "raw" || after != "" && !hashPattern.MatchString(after) {
		return p, ErrInvalid
	}
	// Reserve space for the journal, WAL, replacement, and an interrupted item.
	if !p.Preview && p.Target == "raw" && s.compress {
		return p, errors.New("disable compressed writes before reversal")
	}
	if !p.Preview && free < 8*conversionBytes {
		return p, errors.New("insufficient storage headroom")
	}
	unlock, err := evidenceguard.Lock(ctx, pool, p.Preview)
	if err != nil {
		return p, err
	}
	defer unlock()
	if !p.Preview {
		versioning, e := s.client.GetBucketVersioning(ctx, s.bucket)
		if e != nil || versioning.Status != "" {
			return p, errors.New("conversion requires a verified unversioned bucket")
		}
	}
	// Resolve any interrupted publication before accepting a new operation.
	var pending string
	err = pool.QueryRow(ctx, `SELECT target FROM storage_conversion_journal`).Scan(&pending)
	if err == nil {
		if p.Preview || pending != p.Target {
			return p, errors.New("resume pending conversion first")
		}
		if err = s.finishConversion(ctx, pool); err != nil {
			return p, err
		}
		p.Resumed = true
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return p, err
	}
	rows, err := pool.Query(ctx, `WITH page AS (
 SELECT hash,byte_size FROM retained_objects o WHERE hash>$1
 AND NOT EXISTS (SELECT FROM retention_pending_objects d WHERE d.hash=o.hash)
 ORDER BY hash LIMIT $2)
 SELECT p.hash,p.byte_size,array_agg(DISTINCT r.media_type) FROM page p
 JOIN retained_resources r ON r.object_hash=p.hash GROUP BY p.hash,p.byte_size ORDER BY p.hash`, after, conversionObjects+1)
	if err != nil {
		return p, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (conversionItem, error) {
		var i conversionItem
		var media []string
		e := row.Scan(&i.hash, &i.size, &media)
		for _, mt := range media {
			i.eligible = i.eligible || compressible(mt)
		}
		return i, e
	})
	if err != nil {
		return p, err
	}
	for _, i := range items {
		if p.Scanned == conversionObjects || p.OriginalBytes+i.size > conversionBytes {
			return p, nil
		}
		raw, current, before, e := s.read(ctx, i.hash, i.size)
		if e != nil {
			return p, e
		}
		p.OriginalBytes += i.size
		p.Scanned++
		p.BeforeBytes += before
		afterSize := before
		if current == gzipFormat && p.Target == "raw" || current == "" && i.eligible && p.Target == "gzip" {
			body, format, e := conversionBody(raw, p.Target)
			if e != nil {
				return p, e
			}
			if current != format {
				afterSize = int64(len(body))
				p.Changes++
				if !p.Preview {
					// Commit independently before publishing. finishConversion re-reads
					// and authenticates the recovery copy before touching the live key.
					if _, e = pool.Exec(ctx, `INSERT INTO storage_conversion_journal(hash,original,target) VALUES($1,$2,$3)`, i.hash, raw, p.Target); e != nil {
						return p, e
					}
					if e = s.finishConversion(ctx, pool); e != nil {
						return p, e
					}
				}
			}
		}
		p.AfterBytes += afterSize
		p.Next = i.hash
	}
	p.Done = true
	return p, nil
}

func conversionBody(raw []byte, target string) ([]byte, string, error) {
	if target == "raw" {
		return raw, "", nil
	}
	return encodeOriginal(raw, 6)
}

func (s *S3) finishConversion(ctx context.Context, pool *pgxpool.Pool) error {
	var hash, target string
	var raw []byte
	var size int64
	err := pool.QueryRow(ctx, `SELECT j.hash,j.target,j.original,o.byte_size FROM storage_conversion_journal j JOIN retained_objects o USING(hash)`).Scan(&hash, &target, &raw, &size)
	if err != nil {
		return err
	}
	if int64(len(raw)) != size || digest(raw) != hash {
		return ErrStorage
	}
	body, format, err := conversionBody(raw, target)
	if err != nil {
		return err
	}
	_, live, _, err := s.read(ctx, hash, size)
	if err != nil && !errors.Is(err, errObjectMissing) {
		return err
	}
	if err != nil || live != format {
		if err = s.replace(ctx, hash, size, body, format); err != nil {
			return err
		}
	}
	_, err = pool.Exec(ctx, "DELETE FROM storage_conversion_journal WHERE hash=$1", hash)
	return err
}
