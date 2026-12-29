//go:build roundtrip

package work

import (
	"context"
	"sync"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rtlog "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/log"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type Log struct {
	mu       sync.Mutex
	levels   []rtlog.Level
	statuses [][]rtabi.Tuple2[rttypes.Tone, string]
	titles   []string
	facts    [][]rtlog.Fact
}

func (l *Log) Levels() []rtlog.Level {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]rtlog.Level(nil), l.levels...)
}

func (l *Log) Statuses() [][]rtabi.Tuple2[rttypes.Tone, string] {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([][]rtabi.Tuple2[rttypes.Tone, string](nil), l.statuses...)
}

func (l *Log) Write(
	_ context.Context,
	level rtlog.Level,
	_ string,
) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.levels = append(l.levels, level)
	return nil
}

func (l *Log) Status(
	_ context.Context,
	lines []rtabi.Tuple2[rttypes.Tone, string],
) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.statuses = append(l.statuses, lines)
	return nil
}

func (l *Log) Titles() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.titles...)
}

func (l *Log) ReportedFacts() [][]rtlog.Fact {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([][]rtlog.Fact(nil), l.facts...)
}

func (l *Log) Facts(
	_ context.Context,
	title string,
	rows []rtlog.Fact,
) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.titles = append(l.titles, title)
	l.facts = append(l.facts, rows)
	return nil
}
