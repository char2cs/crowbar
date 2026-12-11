package mcp

import (
	"maps"
	"sync"
)

type CoreMetrics struct {
	mu    sync.Mutex
	stats map[string]CoreToolStat
}

func NewCoreMetrics() *CoreMetrics {
	return &CoreMetrics{stats: map[string]CoreToolStat{}}
}

func (m *CoreMetrics) Record(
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

func (m *CoreMetrics) Snapshot() map[string]CoreToolStat {
	m.mu.Lock()
	defer m.mu.Unlock()
	return maps.Clone(m.stats)
}
