package containment

import (
	"maps"
	"os"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const InflightFile = "inflight"

type Inflight struct {
	root   *os.Root
	mu     sync.Mutex
	counts map[domain.ExtensionID]int
	sealed bool
}

func NewInflight(
	root *os.Root,
) *Inflight {
	return &Inflight{root: root, counts: map[domain.ExtensionID]int{}}
}

func (f *Inflight) Enter(
	id domain.ExtensionID,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.counts[id]++
	if f.counts[id] != 1 {
		return nil
	}
	return f.rewriteLocked()
}

func (f *Inflight) Leave(
	id domain.ExtensionID,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.counts[id] == 0 {
		return nil
	}
	f.counts[id]--
	if f.counts[id] != 0 {
		return nil
	}
	delete(f.counts, id)
	return f.rewriteLocked()
}

func (f *Inflight) MarkClean() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sealed = true
	return WriteInflightMarker(f.root, InflightMarker{Clean: true})
}

func (f *Inflight) rewriteLocked() error {
	if f.sealed {
		return nil
	}
	ids := slices.Collect(maps.Keys(f.counts))
	return WriteInflightMarker(f.root, InflightMarker{IDs: ids})
}
