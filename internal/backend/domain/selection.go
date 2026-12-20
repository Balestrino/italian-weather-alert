package domain

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const versionLimit = 500
const objectLimit = 1000

// Protection reasons overlap. OriginalBytes counts hashes with no surviving
// reference, independently of storage encoding or pending object retries.
type RetentionPreview struct {
	EvaluatedAt                                                 time.Time
	PolicyVersionID                                             int64
	Months                                                      int
	Expired, Protected, Eligible, Selected, Deferred, Oversized int
	Reasons                                                     map[string]int
	UniqueObjects, PendingRetries                               int
	OriginalBytes                                               int64
	ids                                                         []int64
	acts                                                        bool
}

func (r *Retention) Preview(ctx context.Context, at time.Time) (RetentionPreview, error) {
	if r == nil || r.pool == nil || at.IsZero() {
		return RetentionPreview{}, ErrInvalid
	}
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return RetentionPreview{}, err
	}
	defer tx.Rollback(ctx)
	return selectRetention(ctx, tx, at.UTC())
}

const baseReasons = `CASE WHEN EXISTS (SELECT FROM storage_conversion_journal j JOIN retained_resources r ON j.hash=r.object_hash WHERE r.version_id=v.id) THEN 'conversion' END,
CASE WHEN EXISTS (SELECT 1 FROM retention_version_protections p WHERE p.version_id=v.id AND (p.protect_through IS NULL OR p.protect_through >= $1)) THEN 'hold' END,
CASE WHEN EXISTS (
   SELECT 1 FROM domain_local_measures m
   WHERE m.document_version_id=v.id AND m.kind IN ('closure','restriction','prohibition','suspension','activation')
   AND NOT EXISTS (SELECT 1 FROM domain_measure_updates u WHERE u.target_measure_id=m.id AND u.relation IN ('reopens','cancels') AND u.applied_at <= $1)
   AND NOT EXISTS (
     SELECT 1 FROM domain_temporal_values t WHERE t.entity_kind='local_measure' AND t.entity_id=m.id AND t.meaning='validity'
     AND t.id=(SELECT max(t2.id) FROM domain_temporal_values t2 WHERE t2.entity_kind='local_measure' AND t2.entity_id=m.id AND t2.meaning='validity')
     AND t.precision='interval' AND t.end_instant <= $1)) THEN 'measure' END,
CASE WHEN EXISTS (
   SELECT 1 FROM domain_operational_phases p
   WHERE p.document_version_id=v.id
   AND NOT EXISTS (
     SELECT 1 FROM domain_temporal_values t WHERE t.entity_kind='operational_phase' AND t.entity_id=p.id AND t.meaning='validity'
     AND t.id=(SELECT max(t2.id) FROM domain_temporal_values t2 WHERE t2.entity_kind='operational_phase' AND t2.entity_id=p.id AND t2.meaning='validity')
     AND t.precision='interval' AND t.end_instant <= $1)) THEN 'phase' END,
CASE WHEN EXISTS (
   SELECT 1 FROM domain_regional_records rr
   WHERE rr.document_version_id=v.id AND (
	 EXISTS(SELECT 1 FROM domain_local_measures m WHERE m.regional_record_id=rr.id AND m.document_version_id<>v.id) OR
	 EXISTS(SELECT 1 FROM domain_operational_phases p WHERE p.regional_record_id=rr.id AND p.document_version_id<>v.id))) THEN 'regional_record' END`

const baseEdges = ` SELECT (a.result->>'DocumentVersionID')::bigint,p.document_version_id
 FROM ocr_artifacts a JOIN ocr_artifact_associations x ON x.artifact_key=a.artifact_key
 JOIN ocr_page_results p USING(run_id,page_number) WHERE a.state='ready'
 UNION
 SELECT origin.document_version_id,consumer.document_version_id
 FROM processing_segment_checkpoint_uses u
 JOIN processing_segment_checkpoints c USING(stage,configuration,input_sha256)
 JOIN processing_provider_calls call ON call.id=c.call_id
 JOIN processing_runs origin ON origin.id=call.run_id JOIN processing_runs consumer ON consumer.id=u.run_id
 UNION
 SELECT original.document_version_id,current.document_version_id FROM interpretation_reuse u
 JOIN processing_runs original ON original.id=u.original_run_id JOIN processing_runs current ON current.id=u.run_id
 UNION SELECT representative_version_id,document_version_id FROM interpretation_preflight`

func selectRetention(ctx context.Context, tx pgx.Tx, at time.Time) (RetentionPreview, error) {
	p := RetentionPreview{EvaluatedAt: at, Reasons: map[string]int{}}
	var reviews, projections, diagnostics, verification bool
	err := tx.QueryRow(ctx, `SELECT id,months,(SELECT count(*) FROM retention_pending_objects),
 to_regclass('observation_reviews') IS NOT NULL,to_regclass('domain_regional_projections') IS NOT NULL,
 to_regclass('diagnostic_dpc_comparisons') IS NOT NULL,to_regclass('domain_verification_dependencies') IS NOT NULL,
 to_regclass('act_references') IS NOT NULL
 FROM retention_policy_versions ORDER BY id DESC LIMIT 1`).Scan(&p.PolicyVersionID, &p.Months, &p.PendingRetries, &reviews, &projections, &diagnostics, &verification, &p.acts)
	if err != nil {
		return p, err
	}
	reasons := []string{baseReasons}
	if reviews {
		reasons = append(reasons, `CASE WHEN EXISTS(SELECT FROM observation_reviews WHERE version_id=v.id) THEN 'review' END`)
	}
	if projections {
		reasons = append(reasons, `CASE WHEN EXISTS(SELECT FROM domain_regional_projections WHERE document_version_id=v.id) THEN 'projection' END`)
	}
	if diagnostics {
		reasons = append(reasons, `CASE WHEN EXISTS(SELECT FROM diagnostic_dpc_comparisons WHERE v.id IN(dpc_version_id,regional_version_id)) THEN 'diagnostic' END`)
	}
	rows, err := tx.Query(ctx, `SELECT v.id,array_remove(ARRAY[`+strings.Join(reasons, ",")+`],NULL)
 FROM retained_versions v WHERE $1::timestamptz >= ((v.first_acquired_at AT TIME ZONE 'UTC') + make_interval(months => $2)) AT TIME ZONE 'UTC'
 ORDER BY v.first_acquired_at,v.id`, at, p.Months)
	if err != nil {
		return p, err
	}
	var ordered []int64
	for rows.Next() {
		var id int64
		var holds []string
		if err = rows.Scan(&id, &holds); err != nil {
			rows.Close()
			return p, err
		}
		p.Expired++
		for _, reason := range holds {
			p.Reasons[reason]++
		}
		if len(holds) == 0 {
			ordered = append(ordered, id)
		}
	}
	if err = rows.Err(); err != nil {
		return p, err
	}
	edges := baseEdges
	if verification {
		edges += ` UNION SELECT evidence_version_id,supported_version_id FROM domain_verification_dependencies`
	}
	if p.acts {
		edges += ` UNION SELECT c.act_document_version_id,f.document_version_id FROM act_clarifications c
 JOIN act_resolutions r ON r.id=c.resolution_id JOIN act_references f ON f.id=r.reference_id`
	}
	children := map[int64][]int64{}
	if len(ordered) > 0 {
		rows, err = tx.Query(ctx, "SELECT parent,child FROM ("+edges+") AS edges(parent,child) WHERE parent IS NOT NULL AND child IS NOT NULL AND parent<>child")
		if err != nil {
			return p, err
		}
		for rows.Next() {
			var parent, child int64
			if err = rows.Scan(&parent, &child); err != nil {
				rows.Close()
				return p, err
			}
			children[parent] = append(children[parent], child)
		}
		if err = rows.Err(); err != nil {
			return p, err
		}
	}
	p.ids, p.Eligible, p.Oversized = retentionBatch(ordered, children, versionLimit)
	p.Protected = p.Expired - p.Eligible
	p.Reasons["dependency"] = len(ordered) - p.Eligible
	p.Selected = len(p.ids)
	p.Deferred = p.Eligible - p.Selected
	if p.Selected == 0 {
		return p, nil
	}
	err = tx.QueryRow(ctx, `WITH chosen AS (SELECT unnest($1::bigint[]) AS id)
 SELECT count(*),coalesce(sum(byte_size),0) FROM retained_objects o
 WHERE EXISTS (SELECT FROM retained_resources r JOIN chosen c ON r.version_id=c.id WHERE r.object_hash=o.hash)
 AND NOT EXISTS (SELECT FROM retained_resources r WHERE r.object_hash=o.hash AND r.version_id NOT IN (SELECT id FROM chosen))`, p.ids).Scan(&p.UniqueObjects, &p.OriginalBytes)
	return p, err
}

// Edges point from evidence to its consumers. Propagate holds backwards,
// then admit a parent only together with all of its remaining consumers.
func retentionBatch(ordered []int64, children map[int64][]int64, limit int) (ids []int64, eligible, oversized int) {
	free := map[int64]bool{}
	for _, id := range ordered {
		free[id] = true
	}
	parents := map[int64][]int64{}
	var queue []int64
	for parent, kids := range children {
		for _, child := range kids {
			parents[child] = append(parents[child], parent)
			if !free[child] {
				queue = append(queue, child)
			}
		}
	}
	for len(queue) > 0 {
		child := queue[0]
		queue = queue[1:]
		for _, parent := range parents[child] {
			if free[parent] {
				delete(free, parent)
				queue = append(queue, parent)
			}
		}
	}
	eligible = len(free)
	selected := map[int64]bool{}
	for _, id := range ordered {
		if len(ids) == limit {
			break
		}
		if !free[id] || selected[id] {
			continue
		}
		group := []int64{id}
		seen := map[int64]bool{id: true}
		for i := 0; i < len(group) && len(group) <= limit; i++ {
			for _, child := range children[group[i]] {
				if !seen[child] && !selected[child] {
					seen[child] = true
					group = append(group, child)
					if len(group) > limit {
						break
					}
				}
			}
		}
		if len(group) > limit {
			oversized++
		}
		if len(group)+len(ids) > limit {
			continue
		}
		for _, member := range group {
			selected[member] = true
		}
		ids = append(ids, group...)
	}
	return
}
