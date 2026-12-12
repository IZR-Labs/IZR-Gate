package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/izr-labs/izr-gate/internal/api"
	"github.com/izr-labs/izr-gate/internal/config"
	dnsengine "github.com/izr-labs/izr-gate/internal/dns"
	"github.com/izr-labs/izr-gate/internal/dashboard"
	"github.com/izr-labs/izr-gate/internal/filtering"
	"github.com/izr-labs/izr-gate/internal/logs"
	"github.com/izr-labs/izr-gate/internal/rules"
)

func main() {
	logger := log.New(os.Stdout, "[IZR-GATE] ", log.LstdFlags|log.LUTC)

	cfg, err := config.Load("config.json")
	if err != nil {
		logger.Fatalf("configuration error: %v", err)
	}

	if err := os.MkdirAll(cfg.DataDirectory, 0700); err != nil {
		logger.Fatalf("cannot create data directory: %v", err)
	}

	ruleManager := rules.New(filepath.Join(cfg.DataDirectory, "rules.json"))
	if err := ruleManager.Load(); err != nil {
		logger.Fatalf("cannot load rules: %v", err)
	}

	appLogs := logs.New(filepath.Join(cfg.DataDirectory, "queries.jsonl"))
	filter := filtering.New(ruleManager)

	dnsServer := dnsengine.New(
		cfg.DNSAddress,
		cfg.UpstreamDNS,
		filter,
		appLogs,
	)

	apiHandler := api.New(ruleManager, appLogs)

	mux := http.NewServeMux()
	mux.Handle("/api/", apiHandler.Handler())
	mux.Handle("/", dashboard.Handler("web"))

	webServer := &http.Server{
		Addr:              cfg.WebAddress,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	errorsChannel := make(chan error, 2)

	go func() {
		logger.Printf("Starting DNS on %s", cfg.DNSAddress)
		errorsChannel <- dnsServer.Start()
	}()

	go func() {
		logger.Printf("Dashboard: http://%s", cfg.WebAddress)
		err := webServer.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			errorsChannel <- nil
			return
		}
		errorsChannel <- err
	}()

	select {
	case <-ctx.Done():
		logger.Println("Shutdown signal received")

	case err := <-errorsChannel:
		if err != nil {
			logger.Printf("Service stopped: %v", err)
		}
	}

	shutdownContext, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := webServer.Shutdown(shutdownContext); err != nil {
		logger.Printf("HTTP shutdown error: %v", err)
	}

	logger.Println("IZR Gate stopped")
}
