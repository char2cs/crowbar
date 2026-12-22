package usage

import (
	"maps"
	"sync"
)

type Metrics interface {
	Record(
		tool string,
		outcome error,
	)
	Snapshot() map[string]ToolStat
}

type metrics struct {
	mu    sync.Mutex
	stats map[string]ToolStat
}

func New() Metrics {
	return &metrics{stats: map[string]ToolStat{}}
}

func (m *metrics) Record(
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

func (m *metrics) Snapshot() map[string]ToolStat {
	m.mu.Lock()
	defer m.mu.Unlock()
	return maps.Clone(m.stats)
}
