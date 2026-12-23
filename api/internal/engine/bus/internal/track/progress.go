package track

import (
	"maps"
	"slices"
	"sync"
)

const saveEvery = 500

type progress struct {
	mu      sync.Mutex
	pending map[string][]int64
	settled map[string]map[int64]bool
	last    map[string]int64
	saved   map[string]int64
}

func newProgress(
	from map[string]int64,
) *progress {
	last := make(map[string]int64, len(from))
	for source, seq := range from {
		last[source] = seq
	}
	return &progress{
		saved:   maps.Clone(last),
		pending: map[string][]int64{},
		settled: map[string]map[int64]bool{},
		last:    last,
	}
}

func (p *progress) submit(
	source string,
	seq int64,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	queued := p.pending[source]
	if len(queued) > 0 && seq <= queued[len(queued)-1] {
		return
	}
	p.pending[source] = append(queued, seq)
}

func (p *progress) settle(
	source string,
	seq int64,
) (
	cursor int64,
	moved bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	queued := p.pending[source]
	if !slices.Contains(queued, seq) {
		return 0, false
	}
	if p.settled[source] == nil {
		p.settled[source] = map[int64]bool{}
	}
	p.settled[source][seq] = true
	done := 0
	for done < len(queued) && p.settled[source][queued[done]] {
		delete(p.settled[source], queued[done])
		done++
	}
	if done == 0 {
		return 0, false
	}
	cursor = queued[done-1]
	p.pending[source] = slices.Clone(queued[done:])
	p.last[source] = cursor
	return cursor, true
}

func (p *progress) save(
	source string,
	reached int64,
) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	behind := len(p.pending[source]) > 0 && reached-p.saved[source] < saveEvery
	if behind {
		return false
	}
	p.saved[source] = reached
	return true
}

func (p *progress) skip(
	source string,
	next int64,
) (
	cursor int64,
	moved bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.pending[source]) > 0 || next <= p.last[source] {
		return 0, false
	}
	p.last[source] = next
	return next, true
}
