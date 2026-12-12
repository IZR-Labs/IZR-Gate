package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	dnsengine "github.com/izr-labs/izr-gate/internal/dns"
	"github.com/izr-labs/izr-gate/internal/api"
	"github.com/izr-labs/izr-gate/internal/config"
	"github.com/izr-labs/izr-gate/internal/dashboard"
	"github.com/izr-labs/izr-gate/internal/filtering"
	"github.com/izr-labs/izr-gate/internal/logs"
	"github.com/izr-labs/izr-gate/internal/rules"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load("config.json")
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	if err := os.MkdirAll(cfg.DataDirectory, 0700); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	ruleManager := rules.New(
		filepath.Join(cfg.DataDirectory, "rules.json"),
	)

	if err := ruleManager.Load(); err != nil {
		return fmt.Errorf("load rules: %w", err)
	}

	appLogs := logs.New(
		filepath.Join(cfg.DataDirectory, "queries.jsonl"),
	)

	filter := filtering.New(ruleManager)

	dnsServer := dnsengine.New(
		cfg.DNSAddress,
		cfg.UpstreamDNS,
		filter,
		appLogs,
	)

	// Start DNS synchronously so startup failures are detected immediately.
	if err := dnsServer.Start(); err != nil {
		return fmt.Errorf("start DNS service: %w", err)
	}

	log.Printf("%s DNS service listening on %s", cfg.AppName, cfg.DNSAddress)

	apiHandler := api.New(ruleManager, appLogs).Handler()

	mux := http.NewServeMux()
	mux.Handle("/api/", apiHandler)
	mux.Handle("/", dashboard.Handler("web"))

	webServer := &http.Server{
		Addr:              cfg.WebAddress,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf("%s dashboard listening on %s", cfg.AppName, cfg.WebAddress)

		if err := webServer.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	signalContext, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	select {
	case <-signalContext.Done():
		log.Println("Shutdown signal received")

	case err := <-dnsServer.Errors():
		log.Printf("DNS service stopped unexpectedly: %v", err)

	case err := <-serverErrors:
		log.Printf("Dashboard stopped unexpectedly: %v", err)
	}

	shutdownContext, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := webServer.Shutdown(shutdownContext); err != nil {
		log.Printf("Dashboard shutdown error: %v", err)
	}

	if err := dnsServer.Shutdown(); err != nil {
		log.Printf("DNS shutdown error: %v", err)
	}

	log.Println("IZR Gate stopped")

	return nil
}
