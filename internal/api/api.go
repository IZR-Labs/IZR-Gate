package api

import (
	"encoding/json"
	"net/http"

	"github.com/izr-labs/izr-gate/internal/logs"
	"github.com/izr-labs/izr-gate/internal/rules"
)

type API struct {
	Rules *rules.Manager
	Logs  *logs.Logger
}

func New(r *rules.Manager, l *logs.Logger) *API {
	return &API{Rules: r, Logs: l}
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", a.health)
	mux.HandleFunc("GET /api/rules", a.listRules)
	mux.HandleFunc("POST /api/rules", a.addRule)
	mux.HandleFunc("DELETE /api/rules", a.removeRule)
	mux.HandleFunc("GET /api/logs", a.listLogs)

	return mux
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"name":   "IZR Gate",
	})
}

func (a *API) listRules(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.Rules.List())
}

func (a *API) addRule(w http.ResponseWriter, r *http.Request) {
	var item rules.Rule

	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := a.Rules.Add(item.Domain, item.Action); err != nil {
		http.Error(w, "Invalid rule", http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"status": "created",
	})
}

func (a *API) removeRule(w http.ResponseWriter, r *http.Request) {
	var item struct {
		Domain string `json:"domain"`
	}

	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if item.Domain == "" {
		http.Error(w, "Domain is required", http.StatusBadRequest)
		return
	}

	if err := a.Rules.Remove(item.Domain); err != nil {
		http.Error(w, "Could not remove rule", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status": "removed",
	})
}

func (a *API) listLogs(w http.ResponseWriter, r *http.Request) {
	entries, err := a.Logs.List(100)
	if err != nil {
		http.Error(w, "Could not read logs", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, entries)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
