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
	"syscall"
	"time"

	copilothttp "github.com/accountings-pro/api/internal/copilot/adapters/http"
	"github.com/accountings-pro/api/internal/copilot/adapters/ruleengine"
	copilotapp "github.com/accountings-pro/api/internal/copilot/application"
	"github.com/accountings-pro/api/internal/ledger/adapters/goengine"
	ledgerhttp "github.com/accountings-pro/api/internal/ledger/adapters/http"
	ledgermem "github.com/accountings-pro/api/internal/ledger/adapters/memory"
	ledgerapp "github.com/accountings-pro/api/internal/ledger/application"
	"github.com/accountings-pro/api/internal/platform/httpx"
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

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Composition root: wire adapters into application services via ports.
	templateRepo := templatesmem.NewSeededRepository()
	templateService := templatesapp.NewService(templateRepo, prefixedIDGenerator{prefix: "tpl"}, time.Now)
	templateHandler := templateshttp.NewHandler(templateService)

	ledgerEngine := goengine.NewValidator()
	ledgerRepo := ledgermem.NewSeededRepository()
	ledgerService := ledgerapp.NewService(ledgerEngine, ledgerRepo, prefixedIDGenerator{prefix: "je"}, time.Now)
	ledgerHandler := ledgerhttp.NewHandler(ledgerService)

	copilotEngine := ruleengine.NewEngine(ledgerService, templateService, prefixedIDGenerator{prefix: "cop"}, time.Now)
	copilotService := copilotapp.NewService(copilotEngine)
	copilotHandler := copilothttp.NewHandler(copilotService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	templateHandler.RegisterRoutes(mux)
	ledgerHandler.RegisterRoutes(mux)
	copilotHandler.RegisterRoutes(mux)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           withCORS(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("accountings-pro api started", "port", port)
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
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
