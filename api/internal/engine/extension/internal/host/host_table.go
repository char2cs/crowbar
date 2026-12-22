package host

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
)

const (
	callSubject    = "call "
	updatingReason = "%s is updating"
	updateBusy     = "an update of %s is already being applied"
)

type hostTable struct {
	mu        sync.Mutex
	held      map[extension.ID]*Host
	suspended map[extension.ID]struct{}
}

func newHostTable() *hostTable {
	return &hostTable{held: map[extension.ID]*Host{}, suspended: map[extension.ID]struct{}{}}
}

func (h *hostTable) Suspend(
	id extension.ID,
) (
	resume func(),
	err error,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, busy := h.suspended[id]; busy {
		return nil, verdict.Refuse(fmt.Sprintf(updateBusy, id))
	}
	h.suspended[id] = struct{}{}
	return func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.suspended, id)
	}, nil
}

func (h *hostTable) Ensure(
	id extension.ID,
	build func() (*Host, error),
) (
	started *Host,
	err error,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, busy := h.suspended[id]; busy {
		return nil, fault.Unavailable{Reason: fmt.Sprintf(updatingReason, id)}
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

func (h *hostTable) Take(
	id extension.ID,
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

func (h *hostTable) TakeAll() (
	taken map[extension.ID]*Host,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	taken = h.held
	h.held = map[extension.ID]*Host{}
	return taken
}

func (h *hostTable) Usage(
	id extension.ID,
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
	stats := running.Pool.Lifecycle.Stats()
	return stats.Instances, stats.Memory
}

func (h *hostTable) FailCall(
	ctx context.Context,
	traceID trace.ID,
	reason string,
) error {
	h.mu.Lock()
	running := slices.Collect(maps.Values(h.held))
	h.mu.Unlock()
	for _, candidate := range running {
		if err := candidate.Pool.Excluder.FailCall(ctx, traceID, reason); err == nil {
			return nil
		}
	}
	return fault.NotFound{What: callSubject + traceID.String()}
}

func NewTable() Table {
	held := newHostTable()
	return Table{Serving: held, Retiring: held, Leases: held}
}
