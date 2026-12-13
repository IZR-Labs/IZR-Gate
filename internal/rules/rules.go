
package rules

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

var ErrInvalidRule = errors.New("invalid domain or action")

type Rule struct {
	Domain string `json:"domain"`
	Action string `json:"action"`
}

type Manager struct {
	mu    sync.RWMutex
	rules map[string]string
	path  string
}

func New(path string) *Manager {
	return &Manager{
		rules: make(map[string]string),
		path:  path,
	}
}

func normalize(domain string) string {
	domain = strings.ToLower(strings.TrimSpace(domain))
	domain = strings.TrimSuffix(domain, ".")
	domain = strings.TrimPrefix(domain, "*.")
	return domain
}

func validDomain(domain string) bool {
	if len(domain) == 0 || len(domain) > 253 {
		return false
	}

	for _, label := range strings.Split(domain, ".") {
		if len(label) == 0 || len(label) > 63 {
			return false
		}

		if label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}

		for _, c := range label {
			if !((c >= 'a' && c <= 'z') ||
				(c >= '0' && c <= '9') ||
				c == '-') {
				return false
			}
		}
	}

	return true
}

func cloneRules(source map[string]string) map[string]string {
	result := make(map[string]string, len(source))

	for domain, action := range source {
		result[domain] = action
	}

	return result
}

func (m *Manager) Load() error {
	data, err := os.ReadFile(m.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}

	var items []Rule
	if err := json.Unmarshal(data, &items); err != nil {
		return err
	}

	loaded := make(map[string]string)

	for _, item := range items {
		domain := normalize(item.Domain)

		if !validDomain(domain) {
			continue
		}

		if item.Action != "block" && item.Action != "allow" {
			continue
		}

		loaded[domain] = item.Action
	}

	m.mu.Lock()
	m.rules = loaded
	m.mu.Unlock()

	return nil
}

func (m *Manager) Add(domain, action string) error {
	domain = normalize(domain)

	if !validDomain(domain) ||
		(action != "block" && action != "allow") {
		return ErrInvalidRule
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	next := cloneRules(m.rules)
	next[domain] = action

	if err := m.persistLocked(next); err != nil {
		return err
	}

	m.rules = next
	return nil
}

func (m *Manager) Remove(domain string) error {
	domain = normalize(domain)

	if !validDomain(domain) {
		return ErrInvalidRule
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	next := cloneRules(m.rules)
	delete(next, domain)

	if err := m.persistLocked(next); err != nil {
		return err
	}

	m.rules = next
	return nil
}

func (m *Manager) Action(domain string) string {
	domain = normalize(domain)

	m.mu.RLock()
	defer m.mu.RUnlock()

	for current := domain; current != ""; {
		if action, ok := m.rules[current]; ok {
			return action
		}

		i := strings.IndexByte(current, '.')
		if i < 0 {
			break
		}

		current = current[i+1:]
	}

	return ""
}

func (m *Manager) List() []Rule {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]Rule, 0, len(m.rules))

	for domain, action := range m.rules {
		result = append(result, Rule{
			Domain: domain,
			Action: action,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Domain < result[j].Domain
	})

	return result
}

// saveLocked persists the current in-memory rules.
// Callers must hold m.mu.
func (m *Manager) saveLocked() error {
	return m.persistLocked(m.rules)
}

// persistLocked writes a complete snapshot to a temporary file
// and replaces the destination only after the write succeeds.
// Callers must hold m.mu.
func (m *Manager) persistLocked(source map[string]string) error {
	directory := filepath.Dir(m.path)

	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}

	items := make([]Rule, 0, len(source))

	for domain, action := range source {
		items = append(items, Rule{
			Domain: domain,
			Action: action,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Domain < items[j].Domain
	})

	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}

	file, err := os.CreateTemp(directory, ".izr-gate-rules-*.tmp")
	if err != nil {
		return err
	}

	tempPath := file.Name()
	defer os.Remove(tempPath)

	if err := file.Chmod(0600); err != nil {
		_ = file.Close()
		return err
	}

	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}

	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	if err := os.Rename(tempPath, m.path); err != nil {
		return err
	}

	return nil
}
