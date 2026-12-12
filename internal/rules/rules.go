package rules

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
)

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

func (m *Manager) Load() error {
	data, err := os.ReadFile(m.path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}

	var items []Rule
	if err := json.Unmarshal(data, &items); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	for _, item := range items {
		domain := normalize(item.Domain)
		if domain != "" && (item.Action == "block" || item.Action == "allow") {
			m.rules[domain] = item.Action
		}
	}

	return nil
}

func (m *Manager) Add(domain, action string) error {
	domain = normalize(domain)

	if domain == "" || (action != "block" && action != "allow") {
		return os.ErrInvalid
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.rules[domain] = action
	return m.saveLocked()
}

func (m *Manager) Remove(domain string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.rules, normalize(domain))
	return m.saveLocked()
}

func (m *Manager) Action(domain string) string {
	domain = normalize(domain)

	m.mu.RLock()
	defer m.mu.RUnlock()

	for current := domain; current != ""; {
		if action, ok := m.rules[current]; ok {
			return action
		}

		index := strings.IndexByte(current, '.')
		if index < 0 {
			break
		}
		current = current[index+1:]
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
	return result
}

func (m *Manager) saveLocked() error {
	items := make([]Rule, 0, len(m.rules))

	for domain, action := range m.rules {
		items = append(items, Rule{
			Domain: domain,
			Action: action,
		})
	}

	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll("data", 0755); err != nil {
		return err
	}

	return os.WriteFile(m.path, data, 0600)
}

func normalize(domain string) string {
	domain = strings.ToLower(strings.TrimSpace(domain))
	domain = strings.TrimSuffix(domain, ".")
	domain = strings.TrimPrefix(domain, "*.")
	return domain
}
