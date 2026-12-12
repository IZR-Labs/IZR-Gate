package filtering

import "github.com/izr-labs/izr-gate/internal/rules"

type Engine struct {
	Rules *rules.Manager
}

func New(manager *rules.Manager) *Engine {
	return &Engine{Rules: manager}
}

func (e *Engine) IsBlocked(domain string) bool {
	if e == nil || e.Rules == nil {
		return false
	}

	return e.Rules.Action(domain) == "block"
}
