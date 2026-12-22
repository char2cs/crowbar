package usage

import (
	"maps"
	"sync"
)

type Metrics struct {
	mu    sync.Mutex
	stats map[string]ToolStat
}

func New() *Metrics {
	return &Metrics{stats: map[string]ToolStat{}}
}

func (m *Metrics) Record(
	tool string,
	outcome error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	stat := m.stats[tool]
	stat.Calls++
	if outcome != nil {
		stat.Failures++
	}
	m.stats[tool] = stat
}

func (m *Metrics) Snapshot() map[string]ToolStat {
	m.mu.Lock()
	defer m.mu.Unlock()
	return maps.Clone(m.stats)
}
