package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	briefinghttp "github.com/accountings-pro/api/internal/briefing/adapters/http"
	briefingapp "github.com/accountings-pro/api/internal/briefing/application"
	copilothttp "github.com/accountings-pro/api/internal/copilot/adapters/http"
	"github.com/accountings-pro/api/internal/copilot/adapters/llm"
	"github.com/accountings-pro/api/internal/copilot/adapters/ruleengine"
	copilotapp "github.com/accountings-pro/api/internal/copilot/application"
	exceptionshttp "github.com/accountings-pro/api/internal/exceptions/adapters/http"
	exceptionsmem "github.com/accountings-pro/api/internal/exceptions/adapters/memory"
	exceptionsapp "github.com/accountings-pro/api/internal/exceptions/application"
	exceptionsdomain "github.com/accountings-pro/api/internal/exceptions/domain"
	"github.com/accountings-pro/api/internal/ledger/adapters/goengine"
	ledgerhttp "github.com/accountings-pro/api/internal/ledger/adapters/http"
	ledgermem "github.com/accountings-pro/api/internal/ledger/adapters/memory"
	ledgerapp "github.com/accountings-pro/api/internal/ledger/application"
	ledgerdomain "github.com/accountings-pro/api/internal/ledger/domain"
	"github.com/accountings-pro/api/internal/platform/httpx"
	"github.com/accountings-pro/api/internal/platform/postgres"
	templateshttp "github.com/accountings-pro/api/internal/templates/adapters/http"
	templatesmem "github.com/accountings-pro/api/internal/templates/adapters/memory"
	templatesapp "github.com/accountings-pro/api/internal/templates/application"
)

type prefixedIDGenerator struct {
	prefix string
}

func (g prefixedIDGenerator) NewID() string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	return g.prefix + "-" + hex.EncodeToString(buf)
}

type ledgerSnapshotReader struct {
	ledger *ledgerapp.Service
}

func (r ledgerSnapshotReader) ListSnapshots(ctx context.Context) ([]exceptionsdomain.EntrySnapshot, error) {
	entries, err := r.ledger.ListJournalEntries(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]exceptionsdomain.EntrySnapshot, 0, len(entries))
	for _, e := range entries {
		out = append(out, exceptionsdomain.EntrySnapshot{
			ID:          e.ID,
			Reference:   e.Reference,
			Currency:    e.Currency,
			AmountCents: e.TotalDebitCents,
			Confidence:  e.Provenance.Confidence,
			Status:      string(e.Status),
		})
	}
	return out, nil
}

type ledgerExceptionObserver struct {
	exceptions *exceptionsapp.Service
}

func (o ledgerExceptionObserver) OnEntryPosted(ctx context.Context, entry ledgerdomain.PostedEntry) error {
	return o.exceptions.EvaluateEntry(ctx, exceptionsdomain.EntrySnapshot{
		ID:          entry.ID,
		Reference:   entry.Reference,
		Currency:    entry.Currency,
		AmountCents: entry.TotalDebitCents,
		Confidence:  entry.Provenance.Confidence,
		Status:      string(entry.Status),
	})
}

type briefingLedgerReader struct {
	ledger *ledgerapp.Service
}

func (r briefingLedgerReader) ReadLedgerSnapshot(ctx context.Context) (briefingapp.LedgerSnapshot, error) {
	entries, err := r.ledger.ListJournalEntries(ctx)
	if err != nil {
		return briefingapp.LedgerSnapshot{}, err
	}
	summary, err := r.ledger.GetLedgerSummary(ctx)
	if err != nil {
		return briefingapp.LedgerSnapshot{}, err
	}

	postedCount := 0
	reversedCount := 0
	for _, e := range entries {
		if e.Status == ledgerdomain.EntryStatusReversed {
			reversedCount++
		} else {
			postedCount++
		}
	}

	var cashBalance int64
	for _, row := range summary.Accounts {
		if row.AccountCode == "1101" {
			cashBalance = row.NetBalanceCents
			break
		}
	}

	return briefingapp.LedgerSnapshot{
		PostedCount:   postedCount,
		ReversedCount: reversedCount,
		TotalVolume:   summary.TotalDebitCents,
		CashBalance:   cashBalance,
		Balanced:      summary.Balanced,
	}, nil
}

func (r briefingLedgerReader) ReadPeriods(ctx context.Context) ([]briefingapp.PeriodSnapshot, error) {
	periods, err := r.ledger.ListPeriods(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]briefingapp.PeriodSnapshot, 0, len(periods))
	for _, p := range periods {
		out = append(out, briefingapp.PeriodSnapshot{
			Period: p.Period,
			Status: string(p.Status),
		})
	}
	return out, nil
}

type briefingExceptionReader struct {
	exceptions *exceptionsapp.Service
}

func (r briefingExceptionReader) CountOpenExceptions(ctx context.Context) (int, error) {
	items, err := r.exceptions.ListExceptions(ctx, "open")
	if err != nil {
		return 0, err
	}
	return len(items), nil
}

func buildRouter(
	templateRepo templatesapp.TemplateRepository,
	entryRepo ledgerapp.EntryRepository,
	periodRepo ledgerapp.PeriodRepository,
	exceptionRepo exceptionsapp.ExceptionRepository,
	storageMode string,
	llmConfig llm.Config,
) (http.Handler, string) {
	templateService := templatesapp.NewService(templateRepo, prefixedIDGenerator{prefix: "tpl"}, time.Now)
	templateHandler := templateshttp.NewHandler(templateService)

	ledgerEngine := goengine.NewValidator()
	ledgerService := ledgerapp.NewService(ledgerEngine, entryRepo, periodRepo, prefixedIDGenerator{prefix: "je"}, time.Now)
	ledgerHandler := ledgerhttp.NewHandler(ledgerService)

	exceptionsService := exceptionsapp.NewService(
		exceptionRepo,
		ledgerSnapshotReader{ledger: ledgerService},
		prefixedIDGenerator{prefix: "exc"},
		time.Now,
	)
	ledgerService.SetEntryObserver(ledgerExceptionObserver{exceptions: exceptionsService})
	exceptionsHandler := exceptionshttp.NewHandler(exceptionsService)

	briefingService := briefingapp.NewService(
		briefingLedgerReader{ledger: ledgerService},
		briefingExceptionReader{exceptions: exceptionsService},
		time.Now,
	)
	briefingHandler := briefinghttp.NewHandler(briefingService)

	ruleCopilot := ruleengine.NewEngine(ledgerService, templateService, prefixedIDGenerator{prefix: "cop"}, time.Now)
	hybridCopilot := llm.NewHybridEngine(ruleCopilot, ledgerService, prefixedIDGenerator{prefix: "cop"}, time.Now, llmConfig)
	copilotService := copilotapp.NewService(hybridCopilot)
	copilotHandler := copilothttp.NewHandler(copilotService)

	engineLabel := hybridCopilot.EngineLabel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{
			"status":        "ok",
			"storage":       storageMode,
			"copilotEngine": engineLabel,
		})
	})
	templateHandler.RegisterRoutes(mux)
	ledgerHandler.RegisterRoutes(mux)
	exceptionsHandler.RegisterRoutes(mux)
	briefingHandler.RegisterRoutes(mux)
	copilotHandler.RegisterRoutes(mux)

	return withCORS(mux), engineLabel
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Composition root: select Postgres when DATABASE_URL is configured, else fall back to in-memory seeded adapters.
	var (
		templateRepo  templatesapp.TemplateRepository
		entryRepo     ledgerapp.EntryRepository
		periodRepo    ledgerapp.PeriodRepository
		exceptionRepo exceptionsapp.ExceptionRepository
		storageMode   = "memory"
	)

	if databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL")); databaseURL != "" {
		bootCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		store, err := postgres.NewStore(bootCtx, databaseURL)
		cancel()
		if err != nil {
			logger.Error("failed to initialize postgres store", "error", err)
			os.Exit(1)
		}
		defer store.Close()

		templateRepo = store.Templates()
		entryRepo = store.Ledger()
		periodRepo = store.Ledger()
		exceptionRepo = store.Exceptions()
		storageMode = "postgres"
	} else {
		templateRepo = templatesmem.NewSeededRepository()
		memLedger := ledgermem.NewSeededRepository()
		entryRepo = memLedger
		periodRepo = memLedger
		exceptionRepo = exceptionsmem.NewSeededRepository()
	}

	handler, engineLabel := buildRouter(
		templateRepo,
		entryRepo,
		periodRepo,
		exceptionRepo,
		storageMode,
		llm.ConfigFromEnv(),
	)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("accountings-pro api started", "port", port, "storage", storageMode, "copilotEngine", engineLabel)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	logger.Info("accountings-pro api stopped")
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
