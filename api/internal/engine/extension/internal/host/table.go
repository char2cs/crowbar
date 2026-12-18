package host

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	callSubject    = "call "
	updatingReason = "%s is updating"
	updateBusy     = "an update of %s is already being applied"
)

type Table struct {
	mu        sync.Mutex
	held      map[domain.ExtensionID]*Host
	suspended map[domain.ExtensionID]struct{}
}

func NewTable() *Table {
	return &Table{held: map[domain.ExtensionID]*Host{}, suspended: map[domain.ExtensionID]struct{}{}}
}

func (h *Table) Suspend(
	id domain.ExtensionID,
) (
	resume func(),
	err error,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, busy := h.suspended[id]; busy {
		return nil, model.Refused{Reason: fmt.Sprintf(updateBusy, id)}
	}
	h.suspended[id] = struct{}{}
	return func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.suspended, id)
	}, nil
}

func (h *Table) Ensure(
	id domain.ExtensionID,
	build func() (*Host, error),
) (
	started *Host,
	err error,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, busy := h.suspended[id]; busy {
		return nil, model.Unavailable{Reason: fmt.Sprintf(updatingReason, id)}
	}
	existing, found := h.held[id]
	if found {
		return existing, nil
	}
	started, err = build()
	if err != nil {
		return nil, err
	}
	h.held[id] = started
	return started, nil
}

func (h *Table) Take(
	id domain.ExtensionID,
) (
	taken *Host,
	found bool,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	taken, found = h.held[id]
	delete(h.held, id)
	return taken, found
}

func (h *Table) TakeAll() (
	taken map[domain.ExtensionID]*Host,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	taken = h.held
	h.held = map[domain.ExtensionID]*Host{}
	return taken
}

func (h *Table) Usage(
	id domain.ExtensionID,
) (
	instances int,
	memory uint64,
) {
	h.mu.Lock()
	running, found := h.held[id]
	h.mu.Unlock()
	if !found {
		return 0, 0
	}
	stats := running.Pool.Stats()
	return stats.Instances, stats.Memory
}

func (h *Table) FailCall(
	ctx context.Context,
	trace domain.TraceID,
	reason string,
) error {
	h.mu.Lock()
	running := slices.Collect(maps.Values(h.held))
	h.mu.Unlock()
	for _, candidate := range running {
		if err := candidate.Pool.FailCall(ctx, trace, reason); err == nil {
			return nil
		}
	}
	return model.NotFound{What: callSubject + trace.String()}
}
