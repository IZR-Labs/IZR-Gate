package filtering

import (
	"path/filepath"
	"testing"

	"github.com/izr-labs/izr-gate/internal/rules"
)

func TestFilteringEngine(t *testing.T) {
	manager := rules.New(filepath.Join(t.TempDir(), "rules.json"))

	if err := manager.Load(); err != nil {
		t.Fatal(err)
	}

	if err := manager.Add("blocked.example", "block"); err != nil {
		t.Fatal(err)
	}

	if err := manager.Add("allowed.example", "allow"); err != nil {
		t.Fatal(err)
	}

	engine := New(manager)

	tests := []struct {
		domain string
		want   bool
	}{
		{"blocked.example", true},
		{"sub.blocked.example", true},
		{"allowed.example", false},
		{"unknown.example", false},
	}

	for _, test := range tests {
		t.Run(test.domain, func(t *testing.T) {
			if got := engine.IsBlocked(test.domain); got != test.want {
				t.Errorf("IsBlocked(%q) = %v, want %v",
					test.domain, got, test.want)
			}
		})
	}
}

func TestNilEngine(t *testing.T) {
	var engine *Engine

	if engine.IsBlocked("example.com") {
		t.Fatal("nil engine must not block domains")
	}
}
