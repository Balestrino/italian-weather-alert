//go:build integration

package publicquery

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Balestrino/italian-weather-alert/internal/backend/acquisition"
	"github.com/Balestrino/italian-weather-alert/internal/backend/classification"
	"github.com/Balestrino/italian-weather-alert/internal/backend/documents"
	"github.com/Balestrino/italian-weather-alert/internal/backend/domain"
	"github.com/Balestrino/italian-weather-alert/internal/backend/extraction"
	"github.com/Balestrino/italian-weather-alert/internal/backend/jobs"
	"github.com/Balestrino/italian-weather-alert/internal/backend/linking"
	"github.com/Balestrino/italian-weather-alert/internal/backend/processing"
	"github.com/Balestrino/italian-weather-alert/internal/backend/registry"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestLegacyPreviewVersionSelection(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	pool := publicQueryTestDB(t)
	for _, migrate := range []func(context.Context, *pgxpool.Pool) error{registry.Migrate, documents.Migrate, jobs.Migrate, processing.Migrate, acquisition.Migrate, classification.Migrate, extraction.Migrate, linking.Migrate, domain.Migrate, domain.MigrateGeography, domain.MigrateTemporal, domain.MigrateQuality, Migrate} {
		if err := migrate(ctx, pool); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().UTC().Truncate(time.Second)
	reg := registry.New(pool)
	const source, section = "preview-public", "https://calcinaia.example/notices"
	evidence := registry.Evidence{URL: section, Locator: "synthetic preview regression", ObservedAt: now}
	configuration := registry.Configuration{URL: section, Sections: []string{section}, AccessMethod: "fixture", Attribution: "comune-calcinaia", Provenance: &evidence, Policy: registry.Policy{Evidence: &evidence, CollectionPermitted: true, RetentionPermitted: true, PublicationPermitted: true}, Limitations: []string{"synthetic fixture only"}}
	acceptance := registry.Acceptance{Report: evidence, PeriodStart: now.Add(-9 * 24 * time.Hour), PeriodEnd: now.Add(-time.Hour), Sections: []string{section}, ExtractionVerified: true, UpdatesVerified: true, AttachmentsVerified: true, ScannedAttachmentsVerified: true, HistoryVerified: true, FailureBehaviorVerified: true, InterfacesEquivalent: true, CoverageStatus: "accepted_with_limitations", CoverageLimitations: configuration.Limitations}
	for _, err := range []error{
		reg.CreateAuthority(ctx, registry.Authority{ID: "comune-calcinaia", Name: "Comune di Calcinaia", OfficialURL: "https://calcinaia.example"}),
		reg.CreateChannel(ctx, registry.Channel{ID: "calcinaia", PublisherID: "comune-calcinaia", Platform: "municipal-site", URL: "https://calcinaia.example"}),
		reg.CreateSource(ctx, registry.Source{ID: source, AuthorityID: "comune-calcinaia", ChannelID: "calcinaia", ProductID: "municipal", Territory: "050004"}, configuration, "test"),
		reg.RecordPreview(ctx, source, 1, "test", evidence),
		reg.EnableCollection(ctx, source, 1, "test"),
		reg.Accept(ctx, source, 1, "test", acceptance),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	if review, err := reg.ReviewAcceptance(ctx, source, 1, "test", evidence); err != nil || review.Status != "accepted" {
		t.Fatal("review", review, err)
	}
	if err := reg.EnablePublic(ctx, source, 1, "test"); err != nil {
		t.Fatal(err)
	}
	retained := documents.New(pool, &memoryObjects{})
	process := processing.New(pool)
	catalog, err := classification.RegisterCatalog(ctx, process, "fixture", "fixture-model", now)
	if err != nil {
		t.Fatal(err)
	}
	base := now.Add(time.Second)
	ordinaryAt, previewAt, checkedAt, resultAt := base, base.Add(time.Second), base.Add(2*time.Second), base.Add(3*time.Second)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	retain := func(a documents.Acquisition, at time.Time) documents.Version {
		t.Helper()
		v, err := retained.Retain(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		exec(`UPDATE retained_acquisitions SET acquired_at=$2 WHERE id=$1`, a.ID, at)
		exec(`UPDATE retained_versions SET first_acquired_at=$2 WHERE id=$1`, v.ID, at)
		return v
	}
	classify := func(v documents.Version, at time.Time) {
		t.Helper()
		sourceID := source
		run, err := process.StartRun(ctx, processing.RunRequest{IdempotencyKey: fmt.Sprintf("classified-%d", v.ID), Workload: "ordinary", Stage: "classification", ConfigurationVersionID: catalog.ConfigurationVersionID, SourceID: &sourceID, DocumentVersionID: &v.ID, Subject: json.RawMessage(`{}`), CreatedAt: at})
		if err != nil {
			t.Fatal(err)
		}
		irrelevant := false
		if err := classification.NewStore(pool).Put(ctx, classification.Result{RunID: run.ID, DocumentVersionID: v.ID, Status: "classified", Relevant: &irrelevant, ReasonCode: "not_relevant", EvidenceQuote: "Concerto", ContentSHA256: strings.Repeat("a", 64), ContentComplete: true, ProviderResponseID: "fixture", ReturnedModel: "fixture-model", CreatedAt: at}); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []string{"duplicate", "intervening revision", "changed text", "missing attachment", "verified omitted PDF", "latest verified PDF", "observed PDF changed", "PDF verified before preview", "future PDF verification", "non-PDF omitted resource", "unavailable PDF", "changed original with PDF", "different required state", "different media", "different issuer", "other metadata", "empty ordinary date", "non-string ordinary date", "preview date", "processed preview", "ordinary preview receipt", "no check receipt", "future check receipt", "future preview processing", "preview only"} {
		t.Run(tc, func(t *testing.T) {
			url := "https://calcinaia.example/novita/" + strings.ReplaceAll(tc, " ", "-")
			ordinary := documents.Acquisition{ID: "fixture-" + tc, SourceID: source, Configuration: 1, URL: url, Metadata: json.RawMessage(`{"source_publication_date":"2026-10-20"}`), Resources: []documents.Resource{{URL: url, Role: "original", Required: true, SourceID: source, Configuration: 1, MediaType: "text/html", Bytes: []byte(`<main>Concerto</main>`)}}}
			preview := ordinary
			preview.ID, preview.Metadata = "preview-"+tc, json.RawMessage(`{}`)
			preview.Resources = append([]documents.Resource(nil), ordinary.Resources...)
			switch tc {
			case "verified omitted PDF", "latest verified PDF", "observed PDF changed", "PDF verified before preview", "future PDF verification", "non-PDF omitted resource", "unavailable PDF", "changed original with PDF":
				resource := documents.Resource{URL: "https://calcinaia.example/allegato.pdf", Role: "attachment", Required: true, SourceID: source, Configuration: 1, MediaType: "application/pdf", Bytes: []byte("synthetic PDF")}
				if tc == "non-PDF omitted resource" {
					resource.MediaType = "text/plain"
				}
				if tc == "unavailable PDF" {
					resource.Missing, resource.Bytes = "unavailable", nil
				}
				if tc == "changed original with PDF" {
					preview.Resources[0].Bytes = []byte(`<main>Chiusura diversa</main>`)
				}
				ordinary.Resources = append(ordinary.Resources, resource)
				if tc == "observed PDF changed" {
					resource.Bytes = []byte("different observed PDF")
					preview.Resources = append(preview.Resources, resource)
				}
			case "different media":
				preview.Resources[0].MediaType = "text/html; charset=utf-8"
			case "different issuer":
				issuer := "comune-calcinaia"
				ordinary.IssuerID = &issuer
			case "empty ordinary date":
				ordinary.Metadata = json.RawMessage(`{"source_publication_date":""}`)
			case "non-string ordinary date":
				ordinary.Metadata = json.RawMessage(`{"source_publication_date":20261020}`)
			case "changed text":
				preview.Resources[0].Bytes = []byte(`<main>Chiusura del sottopasso</main>`)
			case "missing attachment", "different required state":
				resource := documents.Resource{URL: "https://calcinaia.example/allegato.pdf", Role: "attachment", SourceID: source, Configuration: 1, MediaType: "application/pdf", Bytes: []byte("synthetic PDF")}
				ordinary.Resources = append(ordinary.Resources, resource)
				if tc == "different required state" {
					resource.Required = true
					preview.Resources = append(preview.Resources, resource)
				}
			case "other metadata":
				ordinary.Metadata = json.RawMessage(`{"source_publication_date":"2026-10-20","other":"changed"}`)
			case "preview date":
				preview.Metadata = json.RawMessage(`{"source_publication_date":"2026-10-21"}`)
			}
			old := retain(ordinary, ordinaryAt)
			classify(old, ordinaryAt)
			if tc == "intervening revision" {
				intervening := ordinary
				intervening.ID = "fixture-intervening"
				intervening.Resources = append([]documents.Resource(nil), ordinary.Resources...)
				intervening.Resources[0].Bytes = []byte(`<main>Testo diverso</main>`)
				retain(intervening, ordinaryAt.Add(500*time.Millisecond))
			}
			p := retain(preview, previewAt)
			latestPDF := old.ID
			if tc == "latest verified PDF" {
				other := ordinary
				other.ID = "fixture-older-PDF-edition"
				other.Resources = append([]documents.Resource(nil), ordinary.Resources...)
				other.Resources[1].Bytes = []byte("PDF verified most recently")
				v := retain(other, ordinaryAt.Add(-time.Second))
				classify(v, ordinaryAt)
				other.ID = "check-latest-PDF-edition"
				if _, err := retained.Retain(ctx, other); err != nil {
					t.Fatal(err)
				}
				exec(`UPDATE retained_acquisitions SET acquired_at=$2 WHERE id=$1`, other.ID, checkedAt.Add(500*time.Millisecond))
				latestPDF = v.ID
			}
			if old.ID == p.ID {
				t.Fatal("fixture needs distinct versions")
			}
			if tc != "no check receipt" && tc != "preview only" {
				ordinary.ID = "check-" + tc
				v, err := retained.Retain(ctx, ordinary)
				if err != nil || v.ID != old.ID {
					t.Fatalf("ordinary verification failed: %v %#v", err, v)
				}
				at := checkedAt
				if tc == "future check receipt" || tc == "future PDF verification" {
					at = resultAt.Add(time.Second)
				}
				if tc == "PDF verified before preview" {
					at = ordinaryAt
				}
				exec(`UPDATE retained_acquisitions SET acquired_at=$2 WHERE id=$1`, ordinary.ID, at)
			}
			if tc == "processed preview" || tc == "future preview processing" {
				at := checkedAt
				if tc == "future preview processing" {
					at = resultAt.Add(time.Second)
				}
				classify(p, at)
			}
			if tc == "ordinary preview receipt" {
				preview.ID = "check-preview-verified"
				if _, err := retained.Retain(ctx, preview); err != nil {
					t.Fatal(err)
				}
				exec(`UPDATE retained_acquisitions SET acquired_at=$2 WHERE id=$1`, preview.ID, checkedAt)
			}
			if tc == "preview only" {
				exec(`UPDATE retained_versions SET first_acquired_at=$2 WHERE id=$1`, old.ID, resultAt.Add(time.Second))
			}
			qt := QueryTime{EvaluationTime: resultAt, KnownAt: resultAt}
			query := New(pool)
			// This fixture uses a read-only transaction for the entire query path.
			tx, err := pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(ctx)
			query.pool = tx
			want := p.ID
			if tc == "duplicate" || tc == "intervening revision" || tc == "future preview processing" || tc == "verified omitted PDF" {
				want = old.ID
			}
			if tc == "latest verified PDF" {
				want = latestPDF
			}
			detail, err := query.Document(ctx, DocumentQuery{DocumentID: stringID(old.DocumentID), IncludeVersions: true, QueryTime: qt})
			if err != nil || detail.Document.VersionID != stringID(want) {
				t.Fatalf("selection got %s want %d: %v", detail.Document.VersionID, want, err)
			}
			explicit, err := query.Document(ctx, DocumentQuery{DocumentID: stringID(old.DocumentID), VersionID: stringID(p.ID), QueryTime: qt})
			if err != nil || explicit.Document.VersionID != stringID(p.ID) {
				t.Fatal("explicit preview lost", err)
			}
			if tc != "preview only" && tc != "intervening revision" && tc != "latest verified PDF" && len(detail.Versions) != 2 {
				t.Fatal("retained preview missing from history", len(detail.Versions))
			}
			search, err := query.Search(ctx, SearchQuery{Kind: "document", SourceID: source, QueryTime: qt})
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, d := range search.Documents {
				if d.ID == stringID(old.DocumentID) {
					found = true
					if d.VersionID != detail.Document.VersionID || d.Quality.Interpretation.State != detail.Document.Quality.Interpretation.State {
						t.Fatal("search/detail differ")
					}
				}
			}
			if !found {
				t.Fatal("notice disappeared from search")
			}
			quality, err := query.municipalInterpretation(ctx, source, qt)
			if err != nil {
				t.Fatal("coverage", quality, err)
			}
			if tc == "duplicate" {
				if detail.Document.Quality.Interpretation.State != "supported" || quality.State != "supported" {
					t.Fatal("validated ordinary interpretation was masked", detail.Document.Quality, quality)
				}
				historical := QueryTime{EvaluationTime: previewAt, KnownAt: previewAt}
				beforeCheck, err := query.Document(ctx, DocumentQuery{DocumentID: stringID(old.DocumentID), QueryTime: historical})
				if err != nil || beforeCheck.Document.VersionID != stringID(p.ID) {
					t.Fatal("future ordinary check leaked into history", err)
				}
			}
			if err := tx.Commit(ctx); err != nil {
				t.Fatal("read-only query transaction", err)
			}
		})
	}
}
