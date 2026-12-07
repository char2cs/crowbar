//go:build roundtrip

package roundtrip

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type Log struct {
	mu       sync.Mutex
	levels   []bindings.LogLevel
	statuses [][]bindings.Tuple2[bindings.Tone, string]
}

func (l *Log) Levels() []bindings.LogLevel {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]bindings.LogLevel(nil), l.levels...)
}

func (l *Log) Statuses() [][]bindings.Tuple2[bindings.Tone, string] {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([][]bindings.Tuple2[bindings.Tone, string](nil), l.statuses...)
}

func (l *Log) Write(
	_ context.Context,
	level bindings.LogLevel,
	_ string,
) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.levels = append(l.levels, level)
	return nil
}

func (l *Log) Status(
	_ context.Context,
	lines []bindings.Tuple2[bindings.Tone, string],
) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.statuses = append(l.statuses, lines)
	return nil
}
