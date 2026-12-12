package logs

import (
	"path/filepath"
	"testing"
)

func TestRecordAndReadLogs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "queries.jsonl")
	logger := New(path)

	entry := Entry{
		Domain: "example.com",
		Action: "blocked",
		Client: "127.0.0.1",
	}

	if err := logger.Record(entry); err != nil {
		t.Fatalf("Record failed: %v", err)
	}

	entries, err := logger.List(10)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	if entries[0].Domain != entry.Domain {
		t.Errorf("unexpected domain: %s", entries[0].Domain)
	}

	if entries[0].Action != entry.Action {
		t.Errorf("unexpected action: %s", entries[0].Action)
	}

	if entries[0].Client != entry.Client {
		t.Errorf("unexpected client: %s", entries[0].Client)
	}
}

func TestEmptyLog(t *testing.T) {
	logger := New(filepath.Join(t.TempDir(), "empty.jsonl"))

	entries, err := logger.List(10)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	if len(entries) != 0 {
		t.Fatalf("expected empty logs, got %d", len(entries))
	}
}
