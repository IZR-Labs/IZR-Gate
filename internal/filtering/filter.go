package filtering

import "github.com/izr-labs/izr-gate/internal/rules"

type Engine struct {
	Rules *rules.Manager
}

func New(manager *rules.Manager) *Engine {
	return &Engine{Rules: manager}
}

func (e *Engine) IsBlocked(domain string) bool {
	if e.Rules == nil {
		return false
	}

	switch e.Rules.Action(domain) {
	case "block":
		return true
	case "allow":
		return false
	default:
		return false
	}
}
