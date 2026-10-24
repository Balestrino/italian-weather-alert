package publicquery

import "fmt"

// selectedDocumentVersionSQL prevents legacy metadata-empty preview copies from
// masking the actual ordinary version of an unchanged municipal notice. It does
// not carry an interpretation across different inputs. Only finalized receipts
// and runs known at the requested boundary participate; mutable tracking does not.
// The alias and placeholder are internal SQL fragments, never request values.
func selectedDocumentVersionSQL(version, knownAt string) string {
	return fmt.Sprintf(`COALESCE((
 SELECT ordinary.id FROM retained_acquisitions preview
 JOIN registry_sources source ON source.id=preview.source_id
   AND source.product_id='municipal' AND source.active_revision=preview.configuration
 JOIN retained_versions ordinary ON ordinary.document_id=%[1]s.document_id
 JOIN retained_acquisitions checked ON checked.version_id=ordinary.id
   AND checked.document_id=ordinary.document_id AND checked.source_id=preview.source_id
   AND checked.configuration=preview.configuration AND checked.id LIKE 'check-%%'
   AND checked.acquired_at<=%[2]s
 WHERE preview.version_id=%[1]s.id AND preview.document_id=%[1]s.document_id
 AND preview.id LIKE 'preview-%%' AND preview.acquired_at<=%[2]s
 AND %[1]s.complete AND %[1]s.metadata='{}'::jsonb
 AND NOT EXISTS(SELECT 1 FROM retained_acquisitions acquired
   WHERE acquired.version_id=%[1]s.id AND acquired.acquired_at<=%[2]s AND acquired.id NOT LIKE 'preview-%%')
 AND NOT EXISTS(SELECT 1 FROM processing_runs run
   WHERE run.document_version_id=%[1]s.id AND run.created_at<=%[2]s AND run.workload<>'evaluation')
   AND (ordinary.first_acquired_at,ordinary.id)<(%[1]s.first_acquired_at,%[1]s.id)
   AND ordinary.first_acquired_at<=%[2]s AND ordinary.complete
   AND ordinary.issuer_id IS NOT DISTINCT FROM %[1]s.issuer_id
   AND ordinary.metadata-'source_publication_date'='{}'::jsonb
   AND jsonb_typeof(ordinary.metadata->'source_publication_date')='string'
   AND ordinary.metadata->>'source_publication_date'<>''
   AND (SELECT jsonb_agg(jsonb_build_array(r.url,r.role,r.required,r.source_id,r.media_type,r.object_hash,r.missing) ORDER BY r.url)
        FROM retained_resources r WHERE r.version_id=ordinary.id)
     = (SELECT jsonb_agg(jsonb_build_array(r.url,r.role,r.required,r.source_id,r.media_type,r.object_hash,r.missing) ORDER BY r.url)
        FROM retained_resources r WHERE r.version_id=%[1]s.id)
 ORDER BY ordinary.first_acquired_at DESC,ordinary.id DESC LIMIT 1
 ),%[1]s.id)`, version, knownAt)
}
