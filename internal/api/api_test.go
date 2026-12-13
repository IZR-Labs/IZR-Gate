
package api

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/izr-labs/izr-gate/internal/logs"
	"github.com/izr-labs/izr-gate/internal/rules"
)

func newTestAPI(t *testing.T) http.Handler {
	t.Helper()

	ruleManager := rules.New(
		filepath.Join(t.TempDir(), "rules.json"),
	)

	if err := ruleManager.Load(); err != nil {
		t.Fatal(err)
	}

	logger := logs.New(
		filepath.Join(t.TempDir(), "queries.jsonl"),
	)

	return New(ruleManager, logger).Handler()
}

func performRequest(
	handler http.Handler,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	return performRequestWithHeaders(
		handler,
		method,
		path,
		body,
		"127.0.0.1:8080",
		"",
		"127.0.0.1:12345",
	)
}

func performRequestWithHeaders(
	handler http.Handler,
	method string,
	path string,
	body string,
	host string,
	origin string,
	remoteAddr string,
) *httptest.ResponseRecorder {
	request := httptest.NewRequest(
		method,
		path,
		strings.NewReader(body),
	)

	request.Host = host
	request.RemoteAddr = remoteAddr

	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}

	if origin != "" {
		request.Header.Set("Origin", origin)
	}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	return response
}

func TestHealthEndpoint(t *testing.T) {
	handler := newTestAPI(t)

	response := performRequest(
		handler,
		http.MethodGet,
		"/api/health",
		"",
	)

	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s",
			response.Code, response.Body.String())
	}

	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("expected Cache-Control: no-store")
	}
}

func TestCreateAndListRules(t *testing.T) {
	handler := newTestAPI(t)

	createResponse := performRequest(
		handler,
		http.MethodPost,
		"/api/rules",
		`{"domain":"example.com","action":"block"}`,
	)

	if createResponse.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s",
			createResponse.Code, createResponse.Body.String())
	}

	listResponse := performRequest(
		handler,
		http.MethodGet,
		"/api/rules",
		"",
	)

	if listResponse.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", listResponse.Code)
	}

	if !strings.Contains(listResponse.Body.String(), "example.com") {
		t.Fatal("created rule was not returned by API")
	}
}

func TestDeleteRule(t *testing.T) {
	handler := newTestAPI(t)

	createResponse := performRequest(
		handler,
		http.MethodPost,
		"/api/rules",
		`{"domain":"example.com","action":"block"}`,
	)

	if createResponse.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", createResponse.Code)
	}

	deleteResponse := performRequest(
		handler,
		http.MethodDelete,
		"/api/rules?domain=example.com",
		"",
	)

	if deleteResponse.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s",
			deleteResponse.Code, deleteResponse.Body.String())
	}

	listResponse := performRequest(
		handler,
		http.MethodGet,
		"/api/rules",
		"",
	)

	if strings.Contains(listResponse.Body.String(), "example.com") {
		t.Fatal("deleted rule was still returned")
	}
}

func TestRejectInvalidRule(t *testing.T) {
	handler := newTestAPI(t)

	response := performRequest(
		handler,
		http.MethodPost,
		"/api/rules",
		`{"domain":"example.com","action":"invalid"}`,
	)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", response.Code)
	}
}

func TestRejectRemoteAccess(t *testing.T) {
	handler := newTestAPI(t)

	response := performRequestWithHeaders(
		handler,
		http.MethodGet,
		"/api/health",
		"",
		"127.0.0.1:8080",
		"",
		"192.0.2.10:12345",
	)

	if response.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", response.Code)
	}
}

func TestRejectDNSRebindingHost(t *testing.T) {
	handler := newTestAPI(t)

	response := performRequestWithHeaders(
		handler,
		http.MethodGet,
		"/api/health",
		"",
		"attacker.example",
		"http://attacker.example",
		"127.0.0.1:12345",
	)

	if response.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for DNS rebinding host, got %d",
			response.Code)
	}
}

func TestRejectExternalHostWithoutOrigin(t *testing.T) {
	handler := newTestAPI(t)

	response := performRequestWithHeaders(
		handler,
		http.MethodGet,
		"/api/health",
		"",
		"attacker.example",
		"",
		"127.0.0.1:12345",
	)

	if response.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for external Host, got %d",
			response.Code)
	}
}

func TestAllowLoopbackHosts(t *testing.T) {
	handler := newTestAPI(t)

	tests := []struct {
		name   string
		host   string
		origin string
	}{
		{
			name:   "localhost",
			host:   "localhost:8080",
			origin: "http://localhost:8080",
		},
		{
			name:   "IPv4 loopback",
			host:   "127.0.0.1:8080",
			origin: "http://127.0.0.1:8080",
		},
		{
			name:   "IPv6 loopback",
			host:   "[::1]:8080",
			origin: "http://[::1]:8080",
		},
		{
			name:   "localhost without port",
			host:   "localhost",
			origin: "http://localhost",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := performRequestWithHeaders(
				handler,
				http.MethodGet,
				"/api/health",
				"",
				test.host,
				test.origin,
				"127.0.0.1:12345",
			)

			if response.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d: %s",
					response.Code, response.Body.String())
			}
		})
	}
}

func TestRejectNonLoopbackHostnames(t *testing.T) {
	tests := []string{
		"attacker.example",
		"localhost.attacker.example",
		"127.0.0.2.example",
		"192.0.2.10:8080",
		"localhost.evil",
		"user@localhost",
		"localhost:",
		"localhost:99999",
	}

	for _, host := range tests {
		t.Run(host, func(t *testing.T) {
			if isLoopbackHost(host) {
				t.Fatalf("expected host %q to be rejected", host)
			}
		})
	}
}

func TestAcceptLoopbackHostnames(t *testing.T) {
	tests := []string{
		"localhost",
		"localhost:8080",
		"127.0.0.1",
		"127.0.0.1:8080",
		"[::1]",
		"[::1]:8080",
	}

	for _, host := range tests {
		t.Run(host, func(t *testing.T) {
			if !isLoopbackHost(host) {
				t.Fatalf("expected host %q to be accepted", host)
			}
		})
	}
}

func TestRejectMismatchedOrigin(t *testing.T) {
	handler := newTestAPI(t)

	response := performRequestWithHeaders(
		handler,
		http.MethodGet,
		"/api/health",
		"",
		"127.0.0.1:8080",
		"http://attacker.example",
		"127.0.0.1:12345",
	)

	if response.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", response.Code)
	}
}

func TestRejectInvalidOrigins(t *testing.T) {
	tests := []struct {
		name   string
		origin string
	}{
		{
			name:   "wrong scheme",
			origin: "https://127.0.0.1:8080",
		},
		{
			name:   "origin with path",
			origin: "http://127.0.0.1:8080/path",
		},
		{
			name:   "origin with user information",
			origin: "http://user@127.0.0.1:8080",
		},
		{
			name:   "origin with query",
			origin: "http://127.0.0.1:8080?x=1",
		},
		{
			name:   "null origin",
			origin: "null",
		},
	}

	handler := newTestAPI(t)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := performRequestWithHeaders(
				handler,
				http.MethodGet,
				"/api/health",
				"",
				"127.0.0.1:8080",
				test.origin,
				"127.0.0.1:12345",
			)

			if response.Code != http.StatusForbidden {
				t.Fatalf("expected 403, got %d", response.Code)
			}
		})
	}
}

func TestRejectUnsupportedMethod(t *testing.T) {
	handler := newTestAPI(t)

	response := performRequest(
		handler,
		http.MethodPut,
		"/api/health",
		"",
	)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", response.Code)
	}
}
