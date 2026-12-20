package main

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Balestrino/italian-weather-alert/internal/backoffice"
	"github.com/Balestrino/italian-weather-alert/internal/platform/httpserver"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/Balestrino/italian-weather-alert/internal/backend/acquisition"
	"github.com/Balestrino/italian-weather-alert/internal/backend/acts"
	"github.com/Balestrino/italian-weather-alert/internal/backend/backups"
	"github.com/Balestrino/italian-weather-alert/internal/backend/classification"
	"github.com/Balestrino/italian-weather-alert/internal/backend/config"
	"github.com/Balestrino/italian-weather-alert/internal/backend/diagnostics"
	"github.com/Balestrino/italian-weather-alert/internal/backend/documents"
	"github.com/Balestrino/italian-weather-alert/internal/backend/domain"
	"github.com/Balestrino/italian-weather-alert/internal/backend/embedding"
	"github.com/Balestrino/italian-weather-alert/internal/backend/evaluation"
	"github.com/Balestrino/italian-weather-alert/internal/backend/extraction"
	"github.com/Balestrino/italian-weather-alert/internal/backend/health"
	"github.com/Balestrino/italian-weather-alert/internal/backend/inference"
	"github.com/Balestrino/italian-weather-alert/internal/backend/interpretation"
	"github.com/Balestrino/italian-weather-alert/internal/backend/jobs"
	"github.com/Balestrino/italian-weather-alert/internal/backend/linking"
	"github.com/Balestrino/italian-weather-alert/internal/backend/notifications"
	"github.com/Balestrino/italian-weather-alert/internal/backend/observation"
	"github.com/Balestrino/italian-weather-alert/internal/backend/ocr"
	"github.com/Balestrino/italian-weather-alert/internal/backend/operations"
	"github.com/Balestrino/italian-weather-alert/internal/backend/processing"
	"github.com/Balestrino/italian-weather-alert/internal/backend/publiccopy"
	"github.com/Balestrino/italian-weather-alert/internal/backend/publicquery"
	"github.com/Balestrino/italian-weather-alert/internal/backend/publicview"
	"github.com/Balestrino/italian-weather-alert/internal/backend/registry"
	"github.com/Balestrino/italian-weather-alert/internal/backend/transport/httpapi"
	"github.com/Balestrino/italian-weather-alert/internal/backend/trialcost"
	"github.com/Balestrino/italian-weather-alert/internal/backend/workerdiag"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if !run() {
		os.Exit(1)
	}
}
func run() bool {
	control, controlRequested, controlErr := parseControlCommand(os.Args[1:])
	if controlErr != nil {
		slog.Error("control command failed", "code", controlErrorCode(controlErr))
		return false
	}
	reportCommand := len(os.Args) == 2 && (os.Args[1] == "report-preview" || os.Args[1] == "report-status")
	verificationCommand := len(os.Args) == 3 && (os.Args[1] == "verify-candidate" || os.Args[1] == "verification-receipt") || len(os.Args) == 5 && os.Args[1] == "verification-history"
	projectCommand := len(os.Args) == 3 && os.Args[1] == "project-regional-version"
	zonesCommand := len(os.Args) == 4 && os.Args[1] == "adopt-toscana-zones"
	preflightCommand := len(os.Args) == 4 && os.Args[1] == "interpretation-preflight"
	pendingArchiveCommand := len(os.Args) == 4 && os.Args[1] == "documents-archive-pending"
	archiveCommand := len(os.Args) == 4 && os.Args[1] == "jobs-archive"
	seedCommand := len(os.Args) == 4 && os.Args[1] == "ocr-seed"
	equivalenceCommand := len(os.Args) == 4 && os.Args[1] == "interpretation-equivalence-backfill"
	previewCommand := len(os.Args) == 4 && os.Args[1] == "preview"
	backupResultCommand := len(os.Args) == 6 && os.Args[1] == "backup-result"
	storageMaintenance := len(os.Args) == 2 && os.Args[1] == "storage-inventory" || len(os.Args) == 5 && os.Args[1] == "storage-convert"
	retentionPreview := len(os.Args) == 3 && os.Args[1] == "retention-cleanup" && os.Args[2] == "--dry-run"
	retentionPolicyCommand := len(os.Args) == 3 && os.Args[1] == "retention-policy"
	if !storageMaintenance && ((!controlRequested && !reportCommand && !verificationCommand && !projectCommand && !zonesCommand && !preflightCommand && !pendingArchiveCommand && !archiveCommand && !seedCommand && !equivalenceCommand && !previewCommand && !retentionPolicyCommand && !retentionPreview && !backupResultCommand && len(os.Args) > 2) || (len(os.Args) == 2 && !controlRequested && !reportCommand && os.Args[1] != "check" && os.Args[1] != "inference-catalog-check" && os.Args[1] != "migrate" && os.Args[1] != "storage-init" && os.Args[1] != "storage-recover" && os.Args[1] != "retention-cleanup" && os.Args[1] != "worker" && os.Args[1] != "backup-worker")) {
		slog.Error("unknown command")
		return false
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	c, err := config.Load()
	if err != nil {
		slog.Error("configuration invalid", "reason", err.Error())
		return false
	}
	// Parse only a constant: never send a credential-bearing DSN to logs.
	pc, err := pgxpool.ParseConfig("postgres://iwa@localhost:5432/iwa?sslmode=disable")
	if err != nil {
		slog.Error("database configuration invalid")
		return false
	}
	host, port, err := net.SplitHostPort(c.PostgresHost)
	if err != nil {
		slog.Error("invalid database address")
		return false
	}
	portNumber, err := strconv.ParseUint(port, 10, 16)
	if err != nil || portNumber == 0 {
		slog.Error("invalid database port")
		return false
	}
	pc.ConnConfig.Port = uint16(portNumber)
	pc.ConnConfig.Host = host
	pc.ConnConfig.User = c.PostgresUser
	pc.ConnConfig.Password = c.PostgresPassword
	pc.MaxConns = 4
	pool, err := pgxpool.NewWithConfig(ctx, pc)
	if err != nil {
		slog.Error("database initialization failed")
		return false
	}
	defer pool.Close()
	if controlRequested {
		control.Input = os.Stdin
		if err := executeControlEnvironment(ctx, pool, c.Role, c.Environment, control, os.Stdout); err != nil {
			slog.Error("control command failed", "code", controlErrorCode(err))
			return false
		}
		return true
	}
	if reportCommand {
		if c.Role != "admin" {
			slog.Error("report commands require the admin role")
			return false
		}
		reportCtx, cancel := context.WithTimeout(ctx, 40*time.Second)
		defer cancel()
		if os.Args[1] == "report-status" {
			statuses, err := notifications.New(pool).DailyReportStatuses(reportCtx)
			if err != nil {
				slog.Error("report status unavailable")
				return false
			}
			return json.NewEncoder(os.Stdout).Encode(statuses) == nil
		}
		snapshot, err := (notifications.ReportReader{Pool: pool}).Read(reportCtx, time.Now())
		if err != nil {
			slog.Error("report preview unavailable")
			return false
		}
		mail, err := notifications.RenderReport(snapshot, "Europe/Rome")
		if err != nil {
			return false
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"mail": mail, "snapshot": snapshot}) == nil
	}

	if verificationCommand {
		return executeVerification(ctx, pool, c, os.Args[1:], os.Stdout)
	}
	if projectCommand {
		return projectRegionalVersion(ctx, pool, c)
	}
	if zonesCommand {
		if c.Role != "admin" {
			slog.Error("zone adoption requires the admin role")
			return false
		}
		body, err := os.ReadFile(os.Args[2])
		if err != nil {
			slog.Error("zone input unavailable")
			return false
		}
		id, err := domain.New(pool).AdoptToscanaZones(ctx, body, os.Args[3])
		if err != nil {
			slog.Error("zone adoption failed", "reason", err.Error())
			return false
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]string{"zone_dataset": id}) == nil
	}

	if len(os.Args) == 2 && os.Args[1] == "migrate" {
		if c.Role != "admin" {
			slog.Error("migration requires the admin role")
			return false
		}
		migrationCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		if err := registry.Migrate(migrationCtx, pool); err != nil {
			slog.Error("registry migration failed")
			return false
		}
		if err := documents.Migrate(migrationCtx, pool); err != nil {
			slog.Error("documents migration failed")
			return false
		}
		if err := jobs.Migrate(migrationCtx, pool); err != nil {
			slog.Error("jobs migration failed")
			return false
		}
		if err := processing.Migrate(migrationCtx, pool); err != nil {
			slog.Error("processing migration failed")
			return false
		}
		if err := evaluation.Migrate(migrationCtx, pool); err != nil {
			slog.Error("processing comparison migration failed")
			return false
		}
		if err := acquisition.Migrate(migrationCtx, pool); err != nil {
			slog.Error("acquisition migration failed")
			return false
		}
		if err := observation.Migrate(migrationCtx, pool); err != nil {
			slog.Error("observational trial migration failed")
			return false
		}
		if err := ocr.Migrate(migrationCtx, pool); err != nil {
			slog.Error("OCR migration failed")
			return false
		}
		if err := classification.Migrate(migrationCtx, pool); err != nil {
			slog.Error("classification migration failed")
			return false
		}
		if err := extraction.Migrate(migrationCtx, pool); err != nil {
			slog.Error("extraction migration failed")
			return false
		}
		if err := diagnostics.Migrate(migrationCtx, pool); err != nil {
			slog.Error("diagnostics migration failed")
			return false
		}
		if err := linking.Migrate(migrationCtx, pool); err != nil {
			slog.Error("linking migration failed")
			return false
		}
		if err := embedding.Migrate(migrationCtx, pool); err != nil {
			slog.Error("embedding migration failed")
			return false
		}
		if err := interpretation.Migrate(migrationCtx, pool); err != nil {
			slog.Error("interpretation scheduling migration failed")
			return false
		}
		if err := domain.Migrate(migrationCtx, pool); err != nil {
			slog.Error("domain behavior migration failed")
			return false
		}
		if err := domain.MigrateGeography(migrationCtx, pool); err != nil {
			slog.Error("geography migration failed")
			return false
		}
		if err := domain.MigrateTerritories(migrationCtx, pool); err != nil {
			slog.Error("territorial migration failed")
			return false
		}
		if err := domain.New(pool).BackfillToscana(migrationCtx); err != nil {
			slog.Error("territorial backfill failed")
			return false
		}
		if err := domain.MigrateTemporal(migrationCtx, pool); err != nil {
			slog.Error("measure time migration failed")
			return false
		}
		if err := domain.MigrateQuality(migrationCtx, pool); err != nil {
			slog.Error("quality dimensions migration failed")
			return false
		}
		if err := domain.MigrateRetention(migrationCtx, pool); err != nil {
			slog.Error("retention migration failed")
			return false
		}
		if err := acts.Migrate(migrationCtx, pool); err != nil {
			slog.Error("referenced acts migration failed")
			return false
		}
		if err := publicquery.Migrate(migrationCtx, pool); err != nil {
			slog.Error("public query migration failed")
			return false
		}
		if err := publicview.Migrate(migrationCtx, pool); err != nil {
			slog.Error("public view migration failed")
			return false
		}
		if err := notifications.Migrate(migrationCtx, pool); err != nil {
			slog.Error("notification migration failed")
			return false
		}
		if err := backups.Migrate(migrationCtx, pool); err != nil {
			slog.Error("backup migration failed")
			return false
		}
		if err := trialcost.Migrate(migrationCtx, pool); err != nil {
			slog.Error("trial cost migration failed")
			return false
		}
		readerPassword, err := config.PublicDatabasePassword()
		if err != nil || publicquery.ProvisionReader(migrationCtx, pool, readerPassword) != nil {
			slog.Error("public database role provisioning failed")
			return false
		}
		slog.Info("storage migrations complete")
		return true
	}
	if pendingArchiveCommand {
		if c.Role != "admin" {
			slog.Error("pending document archival requires the admin role")
			return false
		}
		cutoff, parseErr := time.Parse(time.RFC3339Nano, os.Args[2])
		if parseErr != nil {
			slog.Error("pending archival cutoff must be RFC3339")
			return false
		}
		archiveCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		count, archiveErr := interpretation.New(pool, jobs.New(pool), inference.RetryPolicy{}, false).ArchivePending(archiveCtx, cutoff, os.Args[3], time.Now().UTC())
		if archiveErr != nil {
			slog.Error("pending document archival failed; retire old queue work first")
			return false
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]int64{"archived_documents": count}) == nil
	}
	if archiveCommand {
		if c.Role != "admin" {
			slog.Error("job archival requires the admin role")
			return false
		}
		cutoff, parseErr := time.Parse(time.RFC3339Nano, os.Args[2])
		if parseErr != nil {
			slog.Error("job archival cutoff must be RFC3339")
			return false
		}
		archiveCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		counts, archiveErr := jobs.New(pool).ArchiveBefore(archiveCtx, cutoff, os.Args[3], time.Now().UTC())
		if archiveErr != nil {
			slog.Error("job archival failed; running work must finish before archival")
			return false
		}
		return json.NewEncoder(os.Stdout).Encode(counts) == nil
	}
	if len(os.Args) == 2 && os.Args[1] == "inference-catalog-check" {
		if c.Role != "admin" {
			slog.Error("inference catalog check requires the admin role")
			return false
		}
		checkCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		if err := checkInferenceCatalogs(checkCtx, pool); err != nil {
			slog.Error("inference catalog compatibility check failed")
			return false
		}
		slog.Info("inference catalogs compatible; no provider calls or jobs created")
		return true
	}
	if len(os.Args) == 2 && os.Args[1] == "backup-worker" {
		if c.Role != "worker" {
			slog.Error("backup worker requires the worker role")
			return false
		}
		bc, err := backups.LoadConfig(os.Getenv("IWA_BACKUPS_CONFIG_FILE"))
		if err != nil {
			slog.Error("backup configuration invalid")
			return false
		}
		w := &backups.Worker{Store: backups.New(pool), Config: bc}
		if bc.Enabled {
			if bc.Endpoint == c.RustFSURL {
				slog.Error("backup destination must be separate from source storage")
				return false
			}
			sc, err := config.LoadStorage()
			if err != nil {
				slog.Error("backup source configuration invalid")
				return false
			}
			objects, err := configuredStorage(c.RustFSURL, sc)
			if err != nil {
				slog.Error("backup source initialization failed")
				return false
			}
			destination, err := backups.NewS3Destination(bc)
			if err != nil {
				slog.Error("backup destination invalid")
				return false
			}
			w.Objects = objects
			w.Dump = backups.PGDump{Pool: pool}
			w.Destination = destination
		}
		if w.Run(ctx) != nil {
			slog.Error("backup worker failed")
			return false
		}
		return true
	}
	if preflightCommand {
		return prepareInterpretations(ctx, pool, c)
	}
	if seedCommand {
		return seedOCR(ctx, pool, c)
	}
	if equivalenceCommand {
		return backfillEquivalences(ctx, pool, c)
	}
	if backupResultCommand {
		if c.Role != "admin" {
			slog.Error("backup result requires the admin role")
			return false
		}
		at, parseErr := time.Parse(time.RFC3339Nano, os.Args[5])
		if parseErr != nil || (os.Args[4] != "succeeded" && os.Args[4] != "failed") || at.After(time.Now()) {
			slog.Error("invalid backup result")
			return false
		}
		resultCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		if err := notifications.New(pool).RecordBackup(resultCtx, os.Args[2], os.Args[3], os.Args[4] == "succeeded", at); err != nil {
			slog.Error("backup result recording failed")
			return false
		}
		slog.Info("backup result recorded")
		return true
	}
	if storageMaintenance {
		if c.Role != "admin" {
			slog.Error("storage maintenance requires the admin role")
			return false
		}
		sc, err := config.LoadStorage()
		if err != nil {
			slog.Error("storage configuration invalid")
			return false
		}
		objects, err := configuredStorage(c.RustFSURL, sc)
		if err != nil {
			slog.Error("storage initialization failed")
			return false
		}
		op, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
		if os.Args[1] == "storage-inventory" {
			report, err := objects.Inventory(op, pool)
			if err != nil {
				slog.Error("inventory unavailable")
				return false
			}
			return json.NewEncoder(os.Stdout).Encode(report) == nil
		}
		after := os.Args[3]
		if after == "-" {
			after = ""
		}
		available, err := strconv.ParseInt(os.Args[4], 10, 64)
		if err != nil || available < 0 {
			slog.Error("invalid available space")
			return false
		}
		report, err := objects.Convert(op, pool, os.Args[2], after, available)
		if err != nil {
			slog.Error("storage conversion failed", "resumed", report.Resumed)
			return false
		}
		return json.NewEncoder(os.Stdout).Encode(report) == nil
	}
	if retentionPolicyCommand {
		if c.Role != "admin" {
			slog.Error("retention policy change requires the admin role")
			return false
		}
		months, parseErr := strconv.Atoi(os.Args[2])
		if parseErr != nil {
			slog.Error("invalid retention duration")
			return false
		}
		policy, policyErr := domain.NewRetention(pool, nil).SetPolicy(ctx, months, "cli-admin", time.Now())
		if policyErr != nil {
			slog.Error("retention policy change failed")
			return false
		}
		slog.Info("retention policy changed", "version", policy.ID, "months", policy.Months)
		return true
	}
	if retentionPreview || len(os.Args) == 2 && os.Args[1] == "retention-cleanup" {
		if c.Role != "admin" {
			slog.Error("retention cleanup requires the admin role")
			return false
		}
		if retentionPreview {
			previewCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
			defer cancel()
			report, err := domain.NewRetention(pool, nil).Preview(previewCtx, time.Now())
			if err != nil {
				slog.Error("retention preview failed")
				return false
			}
			return json.NewEncoder(os.Stdout).Encode(report) == nil
		}
		sc, loadErr := config.LoadStorage()
		if loadErr != nil {
			slog.Error("storage configuration invalid")
			return false
		}
		objects, storageErr := configuredStorage(c.RustFSURL, sc)
		if storageErr != nil {
			slog.Error("storage initialization failed")
			return false
		}
		cleanupCtx, cancel := context.WithTimeout(ctx, 15*time.Minute)
		defer cancel()
		result, cleanupErr := domain.NewRetention(pool, objects).Cleanup(cleanupCtx, time.Now())
		if cleanupErr != nil {
			slog.Error("retention cleanup failed")
			return false
		}
		slog.Info("retention cleanup complete", "run", result.RunID, "deleted_versions", result.DeletedVersions, "deleted_objects", result.DeletedObjects, "failed_objects", result.FailedObjects, "pending_objects", result.PendingObjects, "cancelled", result.CancelledObjects, "deferred", result.Deferred, "oversized", result.Oversized)
		return json.NewEncoder(os.Stdout).Encode(result) == nil && result.FailedObjects == 0
	}
	if len(os.Args) == 2 && (os.Args[1] == "storage-init" || os.Args[1] == "storage-recover") {
		if c.Role != "admin" {
			slog.Error("storage operation requires the admin role")
			return false
		}
		sc, err := config.LoadStorage()
		if err != nil {
			slog.Error("storage configuration invalid")
			return false
		}
		objects, err := configuredStorage(c.RustFSURL, sc)
		if err != nil {
			slog.Error("storage initialization failed")
			return false
		}
		opCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
		if os.Args[1] == "storage-init" {
			if err = objects.Initialize(opCtx); err != nil {
				slog.Error("storage initialization failed")
				return false
			}
			slog.Info("private object bucket ready")
			return true
		}
		store := documents.New(pool, objects)
		ids, err := store.Pending(opCtx, 100)
		if err != nil {
			slog.Error("pending acquisitions unavailable")
			return false
		}
		failed := 0
		for _, id := range ids {
			if _, err = store.Recover(opCtx, id); err != nil {
				failed++
			}
		}
		slog.Info("storage recovery finished", "examined", len(ids), "failed", failed)
		return failed == 0
	}
	if previewCommand {
		if c.Role != "admin" {
			slog.Error("acquisition preview requires the admin role")
			return false
		}
		revision, parseErr := strconv.Atoi(os.Args[3])
		if parseErr != nil || revision < 1 {
			slog.Error("invalid configuration revision")
			return false
		}
		sc, loadErr := config.LoadStorage()
		if loadErr != nil {
			slog.Error("storage configuration invalid")
			return false
		}
		objects, storageErr := configuredStorage(c.RustFSURL, sc)
		if storageErr != nil {
			slog.Error("storage initialization failed")
			return false
		}
		engine := acquisition.Engine{
			Registry:  registry.New(pool),
			Retained:  documents.New(pool, objects),
			Crawler:   &acquisition.Crawl4AI{BaseURL: c.CrawlURL, Token: c.CrawlToken, Client: &http.Client{Timeout: 90 * time.Second}},
			Resources: &acquisition.DirectHTTP{Client: &http.Client{Timeout: 90 * time.Second}},
		}
		previewCtx, cancel := context.WithTimeout(ctx, 15*time.Minute)
		defer cancel()
		report, previewErr := engine.Preview(previewCtx, os.Args[2], revision, "cli-preview")
		if previewErr != nil {
			slog.Error("acquisition preview failed", "reason", previewErr.Error())
			return false
		}
		if json.NewEncoder(os.Stdout).Encode(report) != nil {
			slog.Error("acquisition preview output failed")
			return false
		}
		return true
	}
	if len(os.Args) == 2 && os.Args[1] == "worker" {
		if c.Role != "worker" {
			slog.Error("worker command requires the worker role")
			return false
		}
		sc, err := config.LoadStorage()
		if err != nil {
			slog.Error("storage configuration invalid")
			return false
		}
		objects, err := configuredStorage(c.RustFSURL, sc)
		if err != nil {
			slog.Error("storage initialization failed")
			return false
		}
		retained := documents.New(pool, objects)
		queue := jobs.New(pool)
		if _, err = jobs.EnqueuePendingDocuments(ctx, queue, retained, time.Now()); err != nil {
			slog.Error("pending acquisition reconciliation failed")
			return false
		}
		hostname, _ := os.Hostname()
		workerID := hostname + ":" + strconv.Itoa(os.Getpid())
		documentWorker := &jobs.Worker{Store: queue, Queue: jobs.DocumentQueue, ID: "documents-" + workerID, Lease: time.Minute, PollInterval: 500 * time.Millisecond, Handlers: map[string]jobs.Handler{jobs.DocumentKind: jobs.DocumentHandler(retained)}}
		inferenceConfig, err := config.LoadInference()
		if err != nil {
			slog.Error("inference configuration invalid")
			return false
		}
		gatePolicy, err := config.LoadProviderGatePolicy()
		if err != nil {
			slog.Error("provider gate configuration invalid")
			return false
		}
		rollout, err := config.LoadEfficiencyRollout()
		if err != nil {
			slog.Error("efficiency rollout configuration invalid")
			return false
		}
		gateStore := processing.New(pool)
		gateBindings := []processing.GateBinding{}
		ocrConfig := inferenceConfig.OCR
		ocrAdapter, err := inference.NewOpenAIChat(ocrConfig.Adapter, ocrConfig.URL, ocrConfig.APIKey, &http.Client{Timeout: ocrConfig.Timeout})
		if err != nil {
			slog.Error("OCR adapter configuration invalid")
			return false
		}
		ocrAdapterGateScope, scopeErr := inference.GateScope(ocrConfig.URL, config.GateAlias("IWA_OCR"))
		if scopeErr != nil {
			slog.Error("provider gate scope invalid")
			return false
		}
		ocrAdapterGate := inference.Gate{Store: gateStore, Scope: ocrAdapterGateScope, Policy: gatePolicy}
		reuseOCR := false
		if value := os.Getenv("IWA_OCR_REUSE_ENABLED"); value != "" {
			reuseOCR, err = strconv.ParseBool(value)
			if err != nil {
				slog.Error("OCR reuse switch invalid")
				return false
			}
		}
		if reuseOCR && len(rollout.OCRSources) == 0 {
			slog.Error("OCR reuse requires an explicit source list")
			return false
		}
		// Keep account holds before claiming even when reuse is enabled: a cold
		// cache must not turn a hold into repeated local attempts.
		gateBindings = append(gateBindings, processing.GateBinding{Kind: ocr.Kind, Scope: ocrAdapterGateScope, Model: ocrConfig.Model})

		ocrCatalog, err := ocr.RegisterCatalog(ctx, processing.New(pool), ocrConfig.Adapter, ocrConfig.Model, time.Now())
		if err != nil {
			slog.Error("OCR catalog registration failed")
			return false
		}
		ocrRunnerLocalConfiguration, err := processing.New(pool).RegisterLocalProcessing(ctx, ocrCatalog.ConfigurationVersionID, time.Now())
		if err != nil {
			slog.Error("local processing configuration registration failed")
			return false
		}
		ocrRunner := &ocr.Runner{DisableThinking: ocrConfig.Adapter == "local-openai-chat", LocalConfigurationVersion: ocrRunnerLocalConfiguration, TextExtractor: ocr.PopplerText{}, ReuseSources: rollout.OCRSources, Documents: retained, Processing: processing.New(pool), Results: ocr.NewStore(pool), Adapter: &inference.GatedAdapter{Gate: ocrAdapterGate, Adapter: &inference.RecordedAdapter{Adapter: ocrAdapter, Ledger: gateStore}}, Renderer: ocr.PopplerRenderer{DPI: 144}, Model: ocrConfig.Model, ConfigurationVersion: ocrCatalog.ConfigurationVersionID, PriceVersion: ocrCatalog.PriceVersionID}
		if reuseOCR {
			rendererID := os.Getenv("IWA_OCR_RENDERER_ID")
			if rendererID == "" {
				slog.Error("OCR reuse requires immutable renderer identity")
				return false
			}
			ocrRunner.Artifacts = ocr.NewStore(pool)
			ocrRunner.ProviderScope = ocrAdapterGateScope
			ocrRunner.RendererIdentity = ocr.PopplerRenderingVersion + ":" + rendererID
		}

		qwenConfig := inferenceConfig.Qwen
		qwenAdapter, err := inference.NewOpenAIChat(qwenConfig.Adapter, qwenConfig.URL, qwenConfig.APIKey, &http.Client{Timeout: qwenConfig.Timeout})
		if err != nil {
			slog.Error("Qwen adapter configuration invalid")
			return false
		}
		qwenAdapterGateScope, scopeErr := inference.GateScope(qwenConfig.URL, config.GateAlias("IWA_QWEN"))
		if scopeErr != nil {
			slog.Error("provider gate scope invalid")
			return false
		}
		qwenAdapterGate := inference.Gate{Store: gateStore, Scope: qwenAdapterGateScope, Policy: gatePolicy}
		gateBindings = append(gateBindings, processing.GateBinding{Kind: classification.Kind, Scope: qwenAdapterGateScope, Model: qwenConfig.Model})
		gateBindings = append(gateBindings, processing.GateBinding{Kind: extraction.Kind, Scope: qwenAdapterGateScope, Model: qwenConfig.Model})
		gateBindings = append(gateBindings, processing.GateBinding{Kind: linking.Kind, Scope: qwenAdapterGateScope, Model: qwenConfig.Model})

		classificationCatalog, err := classification.RegisterCatalog(ctx, processing.New(pool), qwenConfig.Adapter, qwenConfig.Model, time.Now())
		if err != nil {
			slog.Error("classification catalog registration failed")
			return false
		}
		legacyClassification, err := classification.RegisterLegacyCatalog(ctx, processing.New(pool), qwenConfig.Adapter, qwenConfig.Model, time.Now())
		if err != nil {
			slog.Error("legacy classification catalog registration failed")
			return false
		}
		reuseSources := rollout.InterpretationSources
		classificationRunnerLocalConfiguration, err := processing.New(pool).RegisterLocalProcessing(ctx, classificationCatalog.ConfigurationVersionID, time.Now())
		if err != nil {
			slog.Error("local processing configuration registration failed")
			return false
		}
		classificationRunner := &classification.Runner{LocalConfigurationVersion: classificationRunnerLocalConfiguration, OutputFixSources: rollout.OutputFixSources, CheckpointSources: rollout.CheckpointSources, LegacyConfigurationVersion: legacyClassification.ConfigurationVersionID, Checkpoints: processing.New(pool), Manifests: classification.NewStore(pool), ReuseSources: reuseSources, Documents: retained, OCR: ocr.NewStore(pool), Processing: processing.New(pool), Results: classification.NewStore(pool), Adapter: &inference.GatedAdapter{Gate: qwenAdapterGate, Adapter: &inference.RecordedAdapter{Adapter: qwenAdapter, Ledger: gateStore}}, Model: qwenConfig.Model, ConfigurationVersion: classificationCatalog.ConfigurationVersionID, PriceVersion: classificationCatalog.PriceVersionID, DisableThinking: qwenConfig.Adapter == "local-openai-chat" || (qwenConfig.Adapter == "openai-chat" && qwenConfig.Model == "qwen3.8-27b")}
		extractionCatalog, err := extraction.RegisterCatalog(ctx, processing.New(pool), qwenConfig.Adapter, qwenConfig.Model, time.Now())
		if err != nil {
			slog.Error("extraction catalog registration failed")
			return false
		}
		legacyExtraction, err := extraction.RegisterLegacyCatalog(ctx, processing.New(pool), qwenConfig.Adapter, qwenConfig.Model, time.Now())
		if err != nil {
			slog.Error("legacy extraction catalog registration failed")
			return false
		}
		extractionRunnerLocalConfiguration, err := processing.New(pool).RegisterLocalProcessing(ctx, extractionCatalog.ConfigurationVersionID, time.Now())
		if err != nil {
			slog.Error("local processing configuration registration failed")
			return false
		}
		extractionRunner := &extraction.Runner{LocalConfigurationVersion: extractionRunnerLocalConfiguration, OutputFixSources: rollout.OutputFixSources, CheckpointSources: rollout.CheckpointSources, LegacyConfigurationVersion: legacyExtraction.ConfigurationVersionID, Checkpoints: processing.New(pool), Manifests: classification.NewStore(pool), ReuseSources: reuseSources, Documents: retained, OCR: ocr.NewStore(pool), Classifications: classification.NewStore(pool), Processing: processing.New(pool), Results: extraction.NewStore(pool), Adapter: &inference.GatedAdapter{Gate: qwenAdapterGate, Adapter: &inference.RecordedAdapter{Adapter: qwenAdapter, Ledger: gateStore}}, Model: qwenConfig.Model, ConfigurationVersion: extractionCatalog.ConfigurationVersionID, PriceVersion: extractionCatalog.PriceVersionID, DisableThinking: qwenConfig.Adapter == "local-openai-chat" || (qwenConfig.Adapter == "openai-chat" && qwenConfig.Model == "qwen3.8-27b")}
		linkingCatalog, err := linking.RegisterCatalog(ctx, processing.New(pool), qwenConfig.Adapter, qwenConfig.Model, time.Now())
		if err != nil {
			slog.Error("linking catalog registration failed")
			return false
		}
		linkingStore := linking.NewStore(pool)
		linkingRunner := &linking.Runner{Store: linkingStore, Processing: processing.New(pool), Adapter: &inference.GatedAdapter{Gate: qwenAdapterGate, Adapter: &inference.RecordedAdapter{Adapter: qwenAdapter, Ledger: gateStore}}, Model: qwenConfig.Model, ConfigurationVersion: linkingCatalog.ConfigurationVersionID, PriceVersion: linkingCatalog.PriceVersionID, MaxCandidates: 20, DisableThinking: qwenConfig.Adapter == "local-openai-chat" || (qwenConfig.Adapter == "openai-chat" && qwenConfig.Model == "qwen3.8-27b")}
		handlers := map[string]jobs.Handler{ocr.Kind: ocrRunner.Handler(), classification.Kind: classificationRunner.Handler(), extraction.Kind: extractionRunner.Handler(), linking.Kind: linkingRunner.Handler()}
		embeddings := &embeddingRuntime{pool: pool, queue: queue, gateStore: gateStore, policy: gatePolicy, measures: linkingStore}
		handlers[embedding.Kind] = embeddings.handle
		linkingRunner.SemanticConfigurationFor = embeddings.semanticConfiguration
		localFallback, fallbackErr := config.LoadLocalFallback()
		if fallbackErr != nil {
			slog.Error("local fallback configuration invalid")
			return false
		}
		gateBindings, err = addLocalFallback(ctx, gateStore, gatePolicy, localFallback, gateBindings, handlers, classificationRunner, extractionRunner, linkingRunner, ocrRunner)
		if err != nil {
			slog.Error("local fallback initialization failed")
			return false
		}
		interpretationScheduler := interpretation.New(pool, queue, inference.RetryPolicy{MaxAttempts: inferenceConfig.MaxAttempts, BaseDelay: inferenceConfig.RetryBase}, false)
		interpretationScheduler.EmbeddingEnabled = queue.EmbeddingAllowedForRun
		interpretationScheduler.ProjectExtraction = domain.New(pool).ProjectMunicipalExtraction
		interpretationScheduler.ProjectLinks = domain.New(pool).ProjectMunicipalLinks
		actsRunner := &acts.Runner{Pool: pool, Store: acts.NewStore(pool), Documents: retained, OCR: ocr.NewStore(pool), Queue: queue, Policy: inference.RetryPolicy{MaxAttempts: inferenceConfig.MaxAttempts, BaseDelay: inferenceConfig.RetryBase},
			NewAlbo: func(contract *registry.JCityGovAlboContract) acts.AlboClient {
				return &acquisition.JCityGovAlbo{Contract: contract, Client: &http.Client{Timeout: 60 * time.Second}}
			}}
		interpretationScheduler.AfterProjection = actsRunner.AfterProjection
		for kind, handler := range actsRunner.Handlers() {
			handlers[kind] = handler
		}
		interpretationScheduler.Preflight, err = makePreflight(ctx, pool, retained, inferenceConfig, rollout)
		if err != nil {
			slog.Error("preflight configuration invalid")
			return false
		}
		handlers[ocr.Kind] = interpretationScheduler.OCRHandler(handlers[ocr.Kind])
		handlers[classification.Kind] = interpretationScheduler.ClassificationHandler(handlers[classification.Kind])
		handlers[extraction.Kind] = interpretationScheduler.ExtractionHandler(handlers[extraction.Kind])
		handlers[embedding.Kind] = interpretationScheduler.EmbeddingHandler(handlers[embedding.Kind])
		handlers[linking.Kind] = interpretationScheduler.LinkingHandler(handlers[linking.Kind])
		for kind, handler := range handlers {
			handlers[kind] = interpretationScheduler.Guard(handler)
		}
		inferenceWorker := &jobs.Worker{Store: queue, Queue: inference.Queue, ID: "inference-" + workerID, Lease: 20 * time.Minute, PollInterval: 500 * time.Millisecond, Handlers: handlers}
		var nextEquivalentRelease time.Time
		embeddingBindingAdded := false
		inferenceWorker.BeforeClaim = func(c context.Context, at time.Time) error {
			if !embeddingBindingAdded {
				enabled, err := queue.EmbeddingActive(c)
				if err != nil {
					return err
				}
				if enabled {
					_, binding, err := embeddings.initialize(c)
					if err != nil {
						return err
					}
					gateBindings = append(gateBindings, binding)
					embeddingBindingAdded = true
				}
			}

			return gateStore.MaintainQueue(c, func(c context.Context) error {
				if err := gateStore.DeferRecoveryJobs(c, at); err != nil {
					return err
				}
				if !at.Before(nextEquivalentRelease) {
					if err := interpretationScheduler.ReleaseEquivalent(c, at); err != nil {
						return err
					}
					nextEquivalentRelease = at.Add(30 * time.Second)
				}
				if err := interpretationScheduler.DeferEquivalent(c, at); err != nil {
					return err
				}
				return gateStore.DeferHeldJobs(c, gateBindings, at)
			})
		}
		checkEngine := &acquisition.Engine{Registry: registry.New(pool), Retained: retained, Crawler: &acquisition.Crawl4AI{BaseURL: c.CrawlURL, Token: c.CrawlToken, Client: &http.Client{Timeout: 90 * time.Second}}, Resources: &acquisition.DirectHTTP{Client: &http.Client{Timeout: 90 * time.Second}}, Tracking: acquisition.NewTrackingStore(pool)}
		checkWorker := &acquisition.CheckWorker{Store: acquisition.NewScheduleStore(pool), Engine: checkEngine, ID: "acquisition-" + workerID, Lease: 20 * time.Minute, PollInterval: time.Second, Schedule: func(scheduleCtx context.Context, page acquisition.RetainedPage, at time.Time) error {
			version, versionErr := retained.Version(scheduleCtx, page.VersionID)
			if versionErr != nil {
				return versionErr
			}
			for _, resource := range version.Resources {
				if resource.Role == "original" {
					if err := domain.New(pool).RecordConfiguredProvenance(scheduleCtx, resource.SourceID, at); err != nil {
						return err
					}
					break
				}
			}
			if _, err := domain.New(pool).ProjectCFR(scheduleCtx, retained, page.VersionID); err != nil {
				return err
			}
			_, scheduleErr := interpretationScheduler.Automatic(scheduleCtx, interpretation.AcquisitionEvent{DocumentVersionID: page.VersionID, EvidenceHash: page.Hash, Workload: page.Workload, ContentChanged: !page.Changed, DependencyChanged: page.Changed, At: at})
			return scheduleErr
		}}
		notificationConfig, err := notifications.LoadConfig(os.Getenv("IWA_NOTIFICATIONS_CONFIG_FILE"))
		if err != nil {
			slog.Error("notification configuration invalid")
			return false
		}
		var notificationWorker *notifications.Worker
		var dailyReportWorker *notifications.DailyReportWorker
		if notificationConfig.Enabled {
			sender, senderErr := notifications.NewSMTP(notificationConfig)
			if senderErr != nil {
				slog.Error("notification SMTP configuration invalid")
				return false
			}
			notificationWorker = &notifications.Worker{Store: notifications.New(pool), Sender: sender, Config: notificationConfig}
			if notificationConfig.DailyReport != nil && notificationConfig.DailyReport.Enabled {
				dailyReportWorker = &notifications.DailyReportWorker{Store: notifications.New(pool), Reader: notifications.ReportReader{Pool: pool}, Sender: sender, Config: notificationConfig}
				slog.Info("daily report enabled", "local_time", notificationConfig.DailyReport.LocalTime, "timezone", notificationConfig.DailyReport.Timezone)
			}
		}
		if err := processing.New(pool).RecoverInterruptedAttempts(ctx, 0, time.Now()); err != nil {
			slog.Error("interrupted processing recovery unavailable")
			return false
		}
		workerCtx, workerCancel := context.WithCancel(ctx)
		workerCount := 4
		if dailyReportWorker != nil {
			workerCount++
		}
		if notificationWorker != nil {
			workerCount++
		}
		type workerOutcome struct {
			component string
			err       error
		}
		workerErrors := make(chan workerOutcome, workerCount)
		startWorker := func(name string, run func(context.Context) error) {
			go func() { workerErrors <- workerOutcome{name, run(workerCtx)} }()
		}
		report := func(out workerOutcome) {
			op, category, state := workerdiag.Describe(out.err)
			if errors.Is(out.err, jobs.ErrStaleClaim) || errors.Is(out.err, acquisition.ErrStaleCheck) {
				category = "lease_lost"
			}
			slog.Info("worker outcome", "component", out.component, "operation", op, "category", category, "sqlstate", state, "shutdown_requested", workerCtx.Err() != nil)
		}
		if notificationWorker != nil {
			startWorker("notifications", notificationWorker.Run)
		}
		if dailyReportWorker != nil {
			startWorker("daily-report", dailyReportWorker.Run)
		}
		startWorker("documents", documentWorker.Run)
		startWorker("acquisition", checkWorker.Run)
		startWorker("inference", inferenceWorker.Run)
		verificationWorker := &domain.VerificationWorker{Store: domain.New(pool), Documents: retained, Interval: time.Minute}
		startWorker("verification", verificationWorker.Run)
		slog.Info("workers started", "queues", "documents,acquisition,inference")
		first := <-workerErrors
		report(first)
		err = first.err
		workerCancel()
		shutdownTimer := time.NewTimer(15 * time.Second)
		defer shutdownTimer.Stop()
		for i := 1; i < workerCount; i++ {
			var next workerOutcome
			select {
			case next = <-workerErrors:
			case <-shutdownTimer.C:
				slog.Error("worker shutdown timed out", "category", "shutdown_timeout")
				return false
			}
			report(next)
			if err == nil {
				err = next.err
			}
		}
		if err != nil {
			slog.Error("worker stopped unexpectedly")
			return false
		}
		slog.Info("workers stopped")
		return true
	}
	checks := map[string]health.Check{"postgres": pool.Ping, "rustfs": health.HTTP(c.RustFSURL+"/health/ready", ""), "crawl4ai": health.HTTP(c.CrawlURL+"/health", c.CrawlToken)}
	if len(os.Args) == 2 && os.Args[1] == "check" {
		endpoint, authority, err := selfProbe(c.Listen)
		if err != nil {
			return false
		}
		probeCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		return health.HTTPAuthority(endpoint, "", authority)(probeCtx) == nil
	}

	ln, err := net.Listen("tcp", c.Listen)
	if err != nil {
		slog.Error("listener unavailable")
		return false
	}
	slog.Info("service started", "role", c.Role)
	publicLimits := httpapi.PublicLimits{Allowance: c.PublicAllowance, Window: c.PublicWindow, MaxPageSize: c.PublicMaxPageSize, TrustedProxies: c.PublicTrustedProxies}
	var copyDocuments *documents.Store
	if c.Role == "public" && c.PublicCopyAccess {
		storage, loadErr := config.LoadStorage()
		if loadErr != nil {
			slog.Error("public copy storage configuration invalid")
			return false
		}
		objects, storageErr := configuredStorage(c.RustFSURL, storage)
		if storageErr != nil {
			slog.Error("public copy storage initialization failed")
			return false
		}
		copyDocuments = documents.New(pool, objects)
	}
	copyAccess, err := publiccopy.New(pool, copyDocuments, c.PublicCopyAccess, c.PublicBaseURL)
	if err != nil {
		slog.Error("public copy access initialization failed")
		return false
	}
	queries := publicquery.NewForEnvironment(pool, c.Environment)
	publicRuntime := httpapi.PublicRuntime{PublicationScope: queries.PublicationScope, Limits: publicLimits, Views: publicview.NewBounded(pool, c.PublicViewMaxStored), ViewLifetime: c.PublicViewLifetime, CursorKey: []byte(c.PublicCursorKey), Copies: copyAccess}
	var adminRuntime backoffice.AdminRuntime
	var adminPassword string
	if c.Role == "admin" {
		adminPassword, err = config.AdminPassword()
		if err != nil {
			slog.Error("admin password configuration invalid")
			return false
		}
		storage, loadErr := config.LoadStorage()
		if loadErr != nil {
			slog.Error("admin storage configuration invalid")
			return false
		}
		objects, storageErr := configuredStorage(c.RustFSURL, storage)
		if storageErr != nil {
			slog.Error("admin storage initialization failed")
			return false
		}
		reg := registry.New(pool)
		engine := &acquisition.Engine{Registry: reg, Retained: documents.New(pool, objects),
			Crawler:   &acquisition.Crawl4AI{BaseURL: c.CrawlURL, Token: c.CrawlToken, Client: &http.Client{Timeout: 90 * time.Second}},
			Resources: &acquisition.DirectHTTP{Client: &http.Client{Timeout: 90 * time.Second}}}
		evaluations := evaluation.New(pool)
		adminScheduler := interpretation.New(pool, jobs.New(pool), inference.RetryPolicy{MaxAttempts: 3, BaseDelay: time.Second}, false)
		adminScheduler.Evaluations = evaluations
		adminRuntime = backoffice.AdminRuntime{Territories: operations.New(pool), TerritoryConfig: domain.New(pool), Alerts: operations.New(pool), Provider: processing.New(pool), PrivateOrigin: c.AdminPrivateOrigin, Backups: backups.New(pool), Notifications: notifications.New(pool), Operations: operations.New(pool), Diagnostics: diagnostics.New(pool), Jobs: jobs.New(pool), Embedding: jobs.New(pool), Registry: reg, Preview: engine, UnavailableTargets: acquisition.NewDispositionStore(pool), FollowedTargets: acquisition.NewTrackingStore(pool), ActReferences: acts.NewStore(pool), Interpretation: adminScheduler, Evaluations: evaluations, Observations: observation.New(pool), TrialCosts: trialcost.New(pool)}
		if c.Environment == "development" {
			adminRuntime.DevelopmentPublication = domain.NewDevelopmentPublication(pool, c.Environment)
		}
	}
	handler := listenerHandler(c.Role, checks, queries, publicRuntime, adminRuntime, adminPassword)
	if err := httpserver.Serve(ctx, ln, handler); err != nil {
		slog.Error("service stopped unexpectedly")
		return false
	}
	slog.Info("service stopped", "role", c.Role)
	return true
}

func configuredStorage(endpoint string, sc config.Storage) (*documents.S3, error) {
	s, err := documents.NewS3(endpoint, sc.Bucket, sc.AccessKey, sc.SecretKey)
	if err != nil {
		return nil, err
	}
	return s.WithCompression(sc.Compress), nil
}
