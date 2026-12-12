package rules

import (
	"path/filepath"
	"testing"
)

func TestAddAndMatchRules(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rules.json")
	manager := New(path)

	if err := manager.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if err := manager.Add("example.com", "block"); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	if got := manager.Action("example.com"); got != "block" {
		t.Fatalf("expected block, got %q", got)
	}

	if got := manager.Action("sub.example.com"); got != "block" {
		t.Fatalf("expected inherited block, got %q", got)
	}

	if got := manager.Action("other.com"); got != "" {
		t.Fatalf("expected no rule, got %q", got)
	}
}

func TestSpecificRuleOverridesParent(t *testing.T) {
	manager := New(filepath.Join(t.TempDir(), "rules.json"))

	if err := manager.Load(); err != nil {
		t.Fatal(err)
	}

	if err := manager.Add("example.com", "block"); err != nil {
		t.Fatal(err)
	}

	if err := manager.Add("safe.example.com", "allow"); err != nil {
		t.Fatal(err)
	}

	if got := manager.Action("safe.example.com"); got != "allow" {
		t.Fatalf("expected allow, got %q", got)
	}

	if got := manager.Action("other.example.com"); got != "block" {
		t.Fatalf("expected block, got %q", got)
	}
}

func TestRulesPersistAfterReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rules.json")

	first := New(path)

	if err := first.Load(); err != nil {
		t.Fatal(err)
	}

	if err := first.Add("example.org", "block"); err != nil {
		t.Fatal(err)
	}

	second := New(path)

	if err := second.Load(); err != nil {
		t.Fatalf("reload failed: %v", err)
	}

	if got := second.Action("example.org"); got != "block" {
		t.Fatalf("expected persisted block rule, got %q", got)
	}
}
