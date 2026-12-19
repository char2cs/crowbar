package extension

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	callSubject    = "call "
	updatingReason = "%s is updating"
	updateBusy     = "an update of %s is already being applied"
)

type hosts struct {
	mu        sync.Mutex
	held      map[extension.ID]*host
	suspended map[extension.ID]struct{}
}

func newHosts() *hosts {
	return &hosts{held: map[extension.ID]*host{}, suspended: map[extension.ID]struct{}{}}
}

func (h *hosts) suspend(
	id extension.ID,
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

func (h *hosts) ensure(
	id extension.ID,
	build func() (*host, error),
) (
	started *host,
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

func (h *hosts) take(
	id extension.ID,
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
	taken map[extension.ID]*host,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	taken = h.held
	h.held = map[extension.ID]*host{}
	return taken
}

func (h *hosts) usage(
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
	stats := running.pool.Stats()
	return stats.Instances, stats.Memory
}

func (h *hosts) FailCall(
	ctx context.Context,
	trace trace.ID,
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
	return model.NotFound{What: callSubject + trace.String()}
}
