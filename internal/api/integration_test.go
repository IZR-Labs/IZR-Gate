package api_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	mdns "github.com/miekg/dns"

	"github.com/izr-labs/izr-gate/internal/api"
	dnsengine "github.com/izr-labs/izr-gate/internal/dns"
	"github.com/izr-labs/izr-gate/internal/filtering"
	"github.com/izr-labs/izr-gate/internal/logs"
	"github.com/izr-labs/izr-gate/internal/rules"
)

func TestAPIToDNSIntegration(t *testing.T) {
	// Start a local fake upstream DNS server.
	upstreamPacket, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	upstream := &mdns.Server{
		PacketConn: upstreamPacket,
		Handler: mdns.HandlerFunc(func(
			w mdns.ResponseWriter,
			r *mdns.Msg,
		) {
			response := new(mdns.Msg)
			response.SetReply(r)

			for _, question := range r.Question {
				if question.Qtype == mdns.TypeA {
					record, err := mdns.NewRR(
						fmt.Sprintf(
							"%s 60 IN A 192.0.2.10",
							question.Name,
						),
					)

					if err == nil {
						response.Answer = append(
							response.Answer,
							record,
						)
					}
				}
			}

			_ = w.WriteMsg(response)
		}),
	}

	go func() {
		_ = upstream.ActivateAndServe()
	}()

	defer upstream.Shutdown()

	// Create persistent rules and logs.
	dataDir := t.TempDir()

	ruleManager := rules.New(dataDir + "/rules.json")
	if err := ruleManager.Load(); err != nil {
		t.Fatal(err)
	}

	logger := logs.New(dataDir + "/queries.jsonl")
	filter := filtering.New(ruleManager)

	// Reserve a local DNS port.
	probe, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	dnsAddress := probe.LocalAddr().String()
	_ = probe.Close()

	// Start the real DNS server.
	dnsServer := dnsengine.New(
		dnsAddress,
		upstreamPacket.LocalAddr().String(),
		filter,
		logger,
	)

	if err := dnsServer.Start(); err != nil {
		t.Fatal(err)
	}

	defer dnsServer.Shutdown()

	// Start the real API handler.
	apiServer := httptest.NewServer(
		api.New(ruleManager, logger).Handler(),
	)

	defer apiServer.Close()

	httpClient := apiServer.Client()

	// Add a blocking rule through the API.
	addBody := bytes.NewBufferString(
		`{"domain":"integration.example","action":"block"}`,
	)

	addRequest, err := http.NewRequest(
		http.MethodPost,
		apiServer.URL+"/api/rules",
		addBody,
	)
	if err != nil {
		t.Fatal(err)
	}

	addRequest.Header.Set("Content-Type", "application/json")

	addResponse, err := httpClient.Do(addRequest)
	if err != nil {
		t.Fatal(err)
	}

	_ = addResponse.Body.Close()

	if addResponse.StatusCode != http.StatusCreated {
		t.Fatalf(
			"expected rule creation status %d, got %d",
			http.StatusCreated,
			addResponse.StatusCode,
		)
	}

	// Query DNS after adding the block rule.
	queryDNS := func(domain string) *mdns.Msg {
		t.Helper()

		request := new(mdns.Msg)
		request.SetQuestion(
			mdns.Fqdn(domain),
			mdns.TypeA,
		)

		client := &mdns.Client{
			Net:     "udp",
			Timeout: 3 * time.Second,
		}

		response, _, err := client.Exchange(
			request,
			dnsAddress,
		)
		if err != nil {
			t.Fatalf("DNS query failed: %v", err)
		}

		return response
	}

	blockedResponse := queryDNS("integration.example")

	if blockedResponse.Rcode != mdns.RcodeNameError {
		t.Fatalf(
			"expected NXDOMAIN after blocking, got %d",
			blockedResponse.Rcode,
		)
	}

	// Remove the rule through the API.
	deleteRequest, err := http.NewRequest(
		http.MethodDelete,
		apiServer.URL+"/api/rules?domain=integration.example",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	deleteResponse, err := httpClient.Do(deleteRequest)
	if err != nil {
		t.Fatal(err)
	}

	_ = deleteResponse.Body.Close()

	if deleteResponse.StatusCode != http.StatusOK {
		t.Fatalf(
			"expected rule deletion status %d, got %d",
			http.StatusOK,
			deleteResponse.StatusCode,
		)
	}

	// Query DNS again after deleting the rule.
	allowedResponse := queryDNS("integration.example")

	if allowedResponse.Rcode != mdns.RcodeSuccess {
		t.Fatalf(
			"expected successful DNS response after deletion, got %d",
			allowedResponse.Rcode,
		)
	}

	if len(allowedResponse.Answer) == 0 {
		t.Fatal("expected an upstream DNS answer after deletion")
	}

	// Verify that the API exposes both DNS activity records.
	logsResponse, err := httpClient.Get(
		apiServer.URL + "/api/logs?limit=100",
	)
	if err != nil {
		t.Fatal(err)
	}

	defer logsResponse.Body.Close()

	if logsResponse.StatusCode != http.StatusOK {
		t.Fatalf(
			"expected logs status %d, got %d",
			http.StatusOK,
			logsResponse.StatusCode,
		)
	}

	logsBody, err := io.ReadAll(logsResponse.Body)
	if err != nil {
		t.Fatal(err)
	}

	var result map[string]any
	if err := json.Unmarshal(logsBody, &result); err != nil {
		t.Fatal(err)
	}

	encodedLogs := strings.ToLower(string(logsBody))

	if !strings.Contains(encodedLogs, "integration.example") {
		t.Fatal("expected integration.example in DNS logs")
	}

	if !strings.Contains(encodedLogs, "blocked") {
		t.Fatal("expected blocked activity in DNS logs")
	}

	if !strings.Contains(encodedLogs, "allowed") {
		t.Fatal("expected allowed activity in DNS logs")
	}
}
