package usage

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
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

func (m *Metrics) Log(
	ctx context.Context,
) {
	stats := m.Snapshot()
	if len(stats) == 0 {
		return
	}
	names := slices.Sorted(maps.Keys(stats))
	parts := make([]string, 0, len(names))
	for _, name := range names {
		parts = append(parts, fmt.Sprintf("%s=%d/%d", name, stats[name].Calls, stats[name].Failures))
	}
	slog.InfoContext(ctx, "agent tool usage this boot (tool=calls/failures)", "tools", strings.Join(parts, " "))
}
