package extension

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
)

const (
	callSubject    = "call "
	updatingReason = "%s is updating"
	updateBusy     = "an update of %s is already being applied"
)

type hosts struct {
	mu        sync.Mutex
	held      map[domain.ExtensionID]*host
	suspended map[domain.ExtensionID]struct{}
}

func newHosts() *hosts {
	return &hosts{held: map[domain.ExtensionID]*host{}, suspended: map[domain.ExtensionID]struct{}{}}
}

func (h *hosts) suspend(
	id domain.ExtensionID,
) (
	resume func(),
	err error,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, busy := h.suspended[id]; busy {
		return nil, verdict.Refused{Reason: fmt.Sprintf(updateBusy, id)}
	}
	h.suspended[id] = struct{}{}
	return func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.suspended, id)
	}, nil
}

func (h *hosts) ensure(
	id domain.ExtensionID,
	build func() (*host, error),
) (
	started *host,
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

func (h *hosts) take(
	id domain.ExtensionID,
) (
	taken *host,
	found bool,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	taken, found = h.held[id]
	delete(h.held, id)
	return taken, found
}

func (h *hosts) takeAll() (
	taken map[domain.ExtensionID]*host,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	taken = h.held
	h.held = map[domain.ExtensionID]*host{}
	return taken
}

func (h *hosts) usage(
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
	stats := running.pool.Stats()
	return stats.Instances, stats.Memory
}

func (h *hosts) FailCall(
	ctx context.Context,
	trace domain.TraceID,
	reason string,
) error {
	h.mu.Lock()
	running := slices.Collect(maps.Values(h.held))
	h.mu.Unlock()
	for _, candidate := range running {
		if err := candidate.pool.FailCall(ctx, trace, reason); err == nil {
			return nil
		}
	}
	return fault.NotFound{What: callSubject + trace.String()}
}
