package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/aegisops/aegis/internal/app/config"
	"github.com/aegisops/aegis/internal/audit"
	"github.com/aegisops/aegis/internal/contextsvc"
	"github.com/aegisops/aegis/internal/executor"
	"github.com/aegisops/aegis/internal/httpapi"
	"github.com/aegisops/aegis/internal/policy"
	"github.com/aegisops/aegis/internal/workflow"
)

func main() {
	cfg := config.Load()

	auditStore := audit.NewInMemoryStore()
	contextBuilder := contextsvc.NewStaticBuilder()
	policyEngine := policy.NewDefaultEngine()
	executorSvc := executor.NewNoopService()
	orchestrator := workflow.NewOrchestrator(auditStore, contextBuilder, policyEngine, executorSvc)

	server := httpapi.NewServer(cfg, orchestrator)
	httpServer := &http.Server{
		Addr:              cfg.HTTP.ListenAddr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("aegis-api listening on %s", cfg.HTTP.ListenAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server failed: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("http shutdown failed: %v", err)
	}
}
