package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"sekura/backend/internal/agent"
	"sekura/backend/internal/config"
	"sekura/backend/internal/httpapi"
	"sekura/backend/internal/repository"
	"sekura/backend/internal/security"
	"sekura/backend/internal/service"
	"sekura/backend/internal/tools"
)

type toolRunnerAdapter struct {
	reg *tools.Registry
}

func (a *toolRunnerAdapter) Definitions() []agent.ToolDef {
	src := a.reg.Definitions()
	out := make([]agent.ToolDef, 0, len(src))
	for _, td := range src {
		out = append(out, agent.ToolDef{
			Name:        td.Name,
			Description: td.Description,
			Parameters:  td.ParametersSchema,
		})
	}
	return out
}

func (a *toolRunnerAdapter) Execute(ctx context.Context, name string, argsJSON string) (string, error) {
	return a.reg.Execute(ctx, name, argsJSON)
}

func main() {
	cfg := config.Load()

	initCtx, initCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer initCancel()

	var (
		stores      *repository.Stores
		cleanupDB   func()
		storageMode = strings.ToLower(strings.TrimSpace(cfg.StorageMode))
	)

	if storageMode == "memory" {
		stores = repository.NewMemoryStores()
		log.Println("Storage initialized: in-memory mode")
	} else {
		pgStores, cleanup, err := repository.NewPostgresStores(initCtx, cfg.DBURLApp, cfg.DBURLSimRO)
		if err != nil {
			log.Printf("Postgres unavailable (%v); falling back to in-memory store", err)
			stores = repository.NewMemoryStores()
			storageMode = "memory-fallback"
		} else {
			stores = pgStores
			cleanupDB = cleanup
			storageMode = "postgres"
			log.Println("Storage initialized: postgres dual-pool mode")
		}
	}
	if cleanupDB != nil {
		defer cleanupDB()
	}

	authManager := security.NewAuthManager(cfg.JWTSecret, cfg.CookieSecure)
	toolReg := tools.NewRegistry(stores)
	hub := agent.NewSSEHub()

	var initialProvider agent.LLMProvider
	if strings.TrimSpace(cfg.GeminiAPIKey) != "" {
		gp, err := agent.NewGeminiProvider(initCtx, cfg.GeminiAPIKey, cfg.GeminiModel)
		if err != nil {
			log.Printf("GeminiProvider init failed (%v); using MockProvider", err)
			initialProvider = agent.NewMockProvider()
		} else {
			initialProvider = gp
		}
	} else {
		initialProvider = agent.NewMockProvider()
	}
	dynProvider := agent.NewDynamicProvider(initialProvider)
	log.Printf("Agent LLM provider active: %s", dynProvider.Name())

	orchestrator := agent.NewOrchestrator(dynProvider, &toolRunnerAdapter{reg: toolReg}, stores.Cases, hub)

	auditLogger := service.NewAuditLogger(stores.Audit)
	gateSvc := service.NewGateService(stores.Permits, stores.Cases, auditLogger)
	reportSvc := service.NewReportService(stores.Cases, auditLogger)
	hitlSvc := service.NewHITLService(stores.Cases, stores.Drafts, auditLogger)
	dispatcherSvc := service.NewDispatcherService(stores.Cases, stores.Drafts, auditLogger)
	secretBox := security.NewSecretBox(cfg.JWTSecret)
	setupSvc := service.NewSetupService(stores.Settings, stores.Users, stores.Sim, dynProvider, secretBox, auditLogger)

	allowDemoLogin := cfg.AllowDemoLogin
	router := httpapi.NewRouter(httpapi.Dependencies{
		Stores:         stores,
		Auth:           authManager,
		Gate:           gateSvc,
		Report:         reportSvc,
		HITL:           hitlSvc,
		Dispatcher:     dispatcherSvc,
		Audit:          auditLogger,
		Setup:          setupSvc,
		Orchestrator:   orchestrator,
		SSEHub:         hub,
		CORSOrigin:     cfg.CORSOrigin,
		StorageMode:    storageMode,
		LLMProvider:    dynProvider.Name(),
		LLMNameFunc:    dynProvider.Name,
		SetupToken:     cfg.SetupToken,
		AllowDemoLogin: &allowDemoLogin,
	})

	addr := ":" + cfg.Port
	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("Sekura backend listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-errCh:
		log.Fatalf("server error: %v", err)
	case <-sigCtx.Done():
		log.Println("Shutdown signal received, draining connections...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
	log.Println("Sekura backend stopped cleanly")
}
