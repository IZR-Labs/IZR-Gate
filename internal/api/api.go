
package api

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/izr-labs/izr-gate/internal/logs"
	"github.com/izr-labs/izr-gate/internal/rules"
)

type API struct {
	Rules *rules.Manager
	Logs  *logs.Logger
}

func New(ruleManager *rules.Manager, logger *logs.Logger) *API {
	return &API{
		Rules: ruleManager,
		Logs:  logger,
	}
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/health", a.health)
	mux.HandleFunc("/api/rules", a.handleRules)
	mux.HandleFunc("/api/logs", a.handleLogs)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackRequest(r) {
			writeError(w, http.StatusForbidden, "local access only")
			return
		}

		if !isLoopbackHost(r.Host) {
			writeError(w, http.StatusForbidden, "local host only")
			return
		}

		if !sameOrigin(r) {
			writeError(w, http.StatusForbidden, "origin rejected")
			return
		}

		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}

func isLoopbackRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}

	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// isLoopbackHost accepts only localhost and loopback IP addresses.
// Arbitrary hostnames are rejected, even if they resolve to 127.0.0.1.
func isLoopbackHost(authority string) bool {
	if authority == "" {
		return false
	}

	parsed, err := url.Parse("//" + authority)
	if err != nil {
		return false
	}

	if parsed.Host != authority ||
		parsed.User != nil ||
		parsed.Path != "" ||
		parsed.RawQuery != "" ||
		parsed.Fragment != "" {
		return false
	}

	if strings.HasSuffix(authority, ":") {
		return false
	}

	host := parsed.Hostname()
	if host == "" {
		return false
	}

	if port := parsed.Port(); port != "" {
		value, err := strconv.Atoi(port)
		if err != nil || value < 1 || value > 65535 {
			return false
		}
	}

	if strings.EqualFold(host, "localhost") {
		return true
	}

	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")

	// Non-browser clients may not send Origin.
	if origin == "" {
		return true
	}

	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}

	if parsed.User != nil ||
		parsed.Host == "" ||
		parsed.Opaque != "" ||
		parsed.Path != "" ||
		parsed.RawQuery != "" ||
		parsed.Fragment != "" {
		return false
	}

	expectedScheme := "http"
	if r.TLS != nil {
		expectedScheme = "https"
	}

	if !strings.EqualFold(parsed.Scheme, expectedScheme) {
		return false
	}

	if !strings.EqualFold(parsed.Host, r.Host) {
		return false
	}

	return true
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "IZR Gate",
	})
}

func (a *API) handleRules(w http.ResponseWriter, r *http.Request) {
	if a.Rules == nil {
		writeError(w, http.StatusInternalServerError, "rules service unavailable")
		return
	}

	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{
			"rules": a.Rules.List(),
		})

	case http.MethodPost:
		var input struct {
			Domain string `json:"domain"`
			Action string `json:"action"`
		}

		if err := decodeJSON(w, r, &input); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		input.Domain = strings.TrimSpace(input.Domain)
		input.Action = strings.ToLower(strings.TrimSpace(input.Action))

		if input.Domain == "" {
			writeError(w, http.StatusBadRequest, "domain is required")
			return
		}

		if input.Action != "block" && input.Action != "allow" {
			writeError(w, http.StatusBadRequest, "action must be block or allow")
			return
		}

		if err := a.Rules.Add(input.Domain, input.Action); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		writeJSON(w, http.StatusCreated, map[string]string{
			"status": "created",
			"domain": input.Domain,
			"action": input.Action,
		})

	case http.MethodDelete:
		domain := strings.TrimSpace(r.URL.Query().Get("domain"))

		if domain == "" {
			writeError(w, http.StatusBadRequest, "domain query parameter is required")
			return
		}

		if err := a.Rules.Remove(domain); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"status": "deleted",
			"domain": domain,
		})

	default:
		methodNotAllowed(w)
	}
}

func (a *API) handleLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}

	if a.Logs == nil {
		writeError(w, http.StatusInternalServerError, "logs service unavailable")
		return
	}

	limit := 100

	if raw := r.URL.Query().Get("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 1000 {
			writeError(w, http.StatusBadRequest, "limit must be between 1 and 1000")
			return
		}

		limit = value
	}

	entries, err := a.Logs.List(limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read logs")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"logs": entries,
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	if !strings.HasPrefix(
		strings.ToLower(r.Header.Get("Content-Type")),
		"application/json",
	) {
		return errors.New("content-type must be application/json")
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		return err
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("request must contain only one JSON object")
		}

		return err
	}

	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}

func methodNotAllowed(w http.ResponseWriter) {
	w.Header().Set("Allow", "GET, POST, DELETE")
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}
