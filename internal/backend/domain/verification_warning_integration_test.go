//go:build integration

package domain

import (
	"testing"
	"time"

	"github.com/Balestrino/italian-weather-alert/internal/backend/documents"
)

func TestAutomaticMunicipalWarningReceipts(t *testing.T) {
	f := automaticFixture(t)
	w := VerificationWorker{Store: f.store, Documents: f.docs}
	retain := func(source, url, body string) int64 {
		v, err := f.docs.Retain(f.ctx, documents.Acquisition{ID: "test-" + source, SourceID: source, Configuration: 1, URL: url, Resources: []documents.Resource{{URL: url, SourceID: source, Configuration: 1, MediaType: "text/html", Role: "original", Required: true, Bytes: []byte(body)}}})
		if err != nil {
			t.Fatal(err)
		}
		return v.ID
	}
	const site = "https://municipal.example/alert"
	const bulletin = "https://regional.example/criticality"
	candidate := retain("municipal", site, sampleAlert)
	primary := retain("regional", bulletin, sampleEdition)
	claim := warningClaims(verificationLiteral{Text: sampleAlert, Selection: EvidenceSelection{ResourceURL: site, Locator: "municipal body"}}, "2026-04-12")[0]
	base := VerificationCheck{Role: "regional", State: "missing", VerificationEvidence: VerificationEvidence{SourceID: "regional"}}
	match := compareWarning(claim, base, criticalityRows([]byte(sampleEdition), primary, bulletin, "A4", "2026-04-13"))
	claim.search.Result = match.Reason
	request := VerificationRequest{notice: &claim.search, ComparisonOnly: true, CandidateKey: "municipal-warning-1", Kind: "regional_record", MunicipalityISTAT: "050004", Candidate: VerificationEvidence{SourceID: "municipal", VersionID: candidate, Fields: claim.fields}, Checks: []VerificationCheck{match, {Role: "platform", State: "missing", Reason: "no_retained_counterpart", VerificationEvidence: VerificationEvidence{SourceID: "platform"}}}}
	run := func(want int) {
		t.Helper()
		at := time.Now()
		for i := range request.Checks {
			request.Checks[i].CheckedAt = at
		}
		if n, err := w.recordAutomatic(f.ctx, request, at); err != nil || n != want {
			t.Fatalf("new=%d want=%d err=%v", n, want, err)
		}
	}
	run(1)
	run(0)
	request.Checks[0] = base
	request.Checks[0].State = "unavailable"
	request.Checks[0].Reason = "cfr_edition_or_row_ambiguous"
	request.notice.Result = request.Checks[0].Reason
	run(1)
	history, err := f.store.VerificationHistory(f.ctx, "municipal", request.CandidateKey, 0, 10)
	if err != nil || len(history) != 2 {
		t.Fatal(history, err)
	}
	old := history[0]
	if old.Notice == nil || old.Notice.Result != "notice_fields_agree" || old.Outcome != "non_comparable" || old.Admitted || old.PrimaryRecordID != "" || history[1].Outcome != "unavailable" {
		t.Fatal(history)
	}
	if len(old.Candidate.Fields) != 3 || old.Candidate.Fields["risk"].Value != "wind" || old.Candidate.Fields["issuance"].Passage != "" || old.Candidate.Fields["zone"].Passage != "" {
		t.Fatal(old.Candidate)
	}
	if ch := old.Checks[0]; ch.Role != "regional" || ch.VersionID != primary || ch.Fields["zone"].Passage != "A4" || ch.Fields["risk"].Passage != "RISCHIO VENTO" || ch.Fields["level"].Value != "yellow" {
		t.Fatal(ch)
	}
	var deps int
	if err = f.pool.QueryRow(f.ctx, "SELECT count(*) FROM domain_verification_dependencies WHERE receipt_id=$1", old.ID).Scan(&deps); err != nil || deps != 2 {
		t.Fatal(deps, err)
	}
}
