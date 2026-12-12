package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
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
	logger := log.New(os.Stdout, "[IZR-GATE] ", log.LstdFlags)

	cfg, err := config.Load("config.json")
	if err != nil {
		logger.Fatal(err)
	}

	if err := os.MkdirAll(cfg.DataDirectory, 0755); err != nil {
		logger.Fatal(err)
	}

	ruleManager := rules.New(
		filepath.Join(cfg.DataDirectory, "rules.json"),
	)

	if err := ruleManager.Load(); err != nil {
		logger.Fatal(err)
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

	go func() {
		if err := dnsServer.Start(); err != nil {
			logger.Printf("DNS error: %v", err)
		}
	}()

	apiHandler := api.New(ruleManager, appLogs)

	mux := http.NewServeMux()
	mux.Handle("/api/", apiHandler.Handler())
	mux.Handle("/", dashboard.Handler("web"))

	webServer := &http.Server{
		Addr:              cfg.WebAddress,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Printf("Starting %s", cfg.AppName)
	logger.Printf("Dashboard: http://%s", cfg.WebAddress)
	logger.Printf("DNS: %s", cfg.DNSAddress)

	if err := webServer.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		logger.Fatal(err)
	}
}
