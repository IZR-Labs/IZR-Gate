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
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.RemoteAddr = "127.0.0.1:12345"

	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	return recorder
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
		t.Fatalf("expected 200, got %d", response.Code)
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

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/health",
		nil,
	)

	request.RemoteAddr = "192.0.2.10:12345"

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", response.Code)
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
