package server

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/izr-labs/izr-gate/internal/api"
	"github.com/izr-labs/izr-gate/internal/config"
	"github.com/izr-labs/izr-gate/internal/dashboard"
	dnsengine "github.com/izr-labs/izr-gate/internal/dns"
	"github.com/izr-labs/izr-gate/internal/filtering"
	"github.com/izr-labs/izr-gate/internal/logs"
	"github.com/izr-labs/izr-gate/internal/rules"
)

type Server struct {
	logger *log.Logger
}

func New(logger *log.Logger) *Server {
	return &Server{logger: logger}
}

func (s *Server) Run() error {
	cfg, err := config.Load("config.json")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(cfg.DataDirectory, 0755); err != nil {
		return err
	}

	ruleManager := rules.New(filepath.Join(cfg.DataDirectory, "rules.json"))
	if err := ruleManager.Load(); err != nil {
		return err
	}

	appLogs := logs.New(filepath.Join(cfg.DataDirectory, "queries.jsonl"))
	filter := filtering.New(ruleManager)

	dnsServer := dnsengine.New(
		cfg.DNSAddress,
		cfg.UpstreamDNS,
		filter,
		appLogs,
	)

	go func() {
		if err := dnsServer.Start(); err != nil {
			s.logger.Printf("DNS server stopped: %v", err)
		}
	}()

	apiHandler := api.New(ruleManager, appLogs)

	mux := http.NewServeMux()
	mux.Handle("/api/", apiHandler.Handler())
	mux.Handle("/", dashboard.Handler("web"))

	httpServer := &http.Server{
		Addr:              cfg.WebAddress,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	s.logger.Printf("%s starting", cfg.AppName)
	s.logger.Printf("Dashboard: http://%s", cfg.WebAddress)
	s.logger.Printf("DNS: %s", cfg.DNSAddress)

	return httpServer.ListenAndServe()
}
