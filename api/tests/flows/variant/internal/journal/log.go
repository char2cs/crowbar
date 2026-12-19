package journal

import (
	"slices"
	"sync"
)

type Log struct {
	Mu      sync.Mutex
	Journal []string
	FailOn  map[string]error
}

func (l *Log) Record(
	op string,
) error {
	l.Mu.Lock()
	defer l.Mu.Unlock()
	l.Journal = append(l.Journal, op)
	return l.FailOn[op]
}

func (l *Log) Ops() []string {
	l.Mu.Lock()
	defer l.Mu.Unlock()
	return slices.Clone(l.Journal)
}
