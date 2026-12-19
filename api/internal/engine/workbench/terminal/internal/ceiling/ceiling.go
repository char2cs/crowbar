package ceiling

import (
	"context"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/persist"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/registry"
)

type Ceiling struct {
	reg    *registry.Registry
	life   *lifecycle.Lifecycle
	store  *persist.Persister
	limits Limits
}

func New(
	reg *registry.Registry,
	life *lifecycle.Lifecycle,
	store *persist.Persister,
	limits Limits,
) *Ceiling {
	return &Ceiling{reg: reg, life: life, store: store, limits: limits}
}

func (c *Ceiling) Sweep(
	ctx context.Context,
) {
	for _, ent := range c.reg.Snapshot() {
		c.store.Flush(ctx, ent)
	}
	for _, detached := range c.detachedByOwner() {
		c.suspendExcess(ctx, detached)
	}
	c.enforce(ctx)
}

func (c *Ceiling) candidates() (
	out []candidate,
) {
	ents := c.reg.Snapshot()
	out = make([]candidate, 0, len(ents))
	for _, ent := range ents {
		out = append(out, candidateOf(ent))
	}
	return out
}

func byLastActive(
	a candidate,
	b candidate,
) int {
	return a.lastActive.Compare(b.lastActive)
}

func sortOldestFirst(
	cs []candidate,
) {
	slices.SortStableFunc(cs, byLastActive)
}

func (c *Ceiling) oldestFirst() (
	cs []candidate,
) {
	cs = c.candidates()
	sortOldestFirst(cs)
	return cs
}

func (c *Ceiling) detachedByOwner() (
	byOwner map[string][]candidate,
) {
	byOwner = make(map[string][]candidate)
	for _, cand := range c.candidates() {
		if cand.detached {
			key := cand.ent.Owner.Key()
			byOwner[key] = append(byOwner[key], cand)
		}
	}
	return byOwner
}

func (c *Ceiling) suspendExcess(
	ctx context.Context,
	detached []candidate,
) {
	excess := max(len(detached)-c.limits.SoftPerOwner, 0)
	idle := slices.DeleteFunc(slices.Clone(detached), func(cand candidate) bool { return !cand.idle })
	sortOldestFirst(idle)
	for _, cand := range idle[:min(excess, len(idle))] {
		c.life.SuspendEntry(ctx, cand.ent, lifecycle.Idle)
	}
}

func (c *Ceiling) underCeiling() bool {
	ents := c.reg.Snapshot()
	var bytes int64
	for _, ent := range ents {
		bytes += modelBytesOf(ent)
	}
	return len(ents) <= c.limits.MaxSessions && bytes <= c.limits.MaxModelBytes
}

func modelBytesOf(
	ent *entry.Entry,
) int64 {
	ent.Mu.Lock()
	defer ent.Mu.Unlock()
	switch ent.State {
	case entry.Live:
		return ent.Live().ModelBytes()
	case entry.Suspended:
		return int64(len(ent.Blob))
	case entry.Exited, entry.Removed:
		return 0
	}
	return 0
}

func (c *Ceiling) enforce(
	ctx context.Context,
) {
	steps := []func(context.Context){
		c.dropCachedBlobs,
		c.suspendIdleDetached,
		c.suspendForcedDetached,
		c.evictSuspended,
	}
	for _, step := range steps {
		if c.underCeiling() {
			return
		}
		step(ctx)
	}
}

func (c *Ceiling) dropCachedBlobs(
	_ context.Context,
) {
	for _, cand := range c.oldestFirst() {
		if c.underCeiling() {
			return
		}
		if s := cand.ent.Live(); s != nil {
			s.DropCachedBlob()
		}
	}
}

func (c *Ceiling) suspendIdleDetached(
	ctx context.Context,
) {
	for _, cand := range c.oldestFirst() {
		if c.underCeiling() {
			return
		}
		if cand.idle {
			c.life.SuspendEntry(ctx, cand.ent, lifecycle.Idle)
		}
	}
}

func (c *Ceiling) suspendForcedDetached(
	ctx context.Context,
) {
	for _, cand := range c.oldestFirst() {
		if c.underCeiling() {
			return
		}
		if cand.detached {
			c.life.SuspendEntry(ctx, cand.ent, lifecycle.Forced)
		}
	}
}

func (c *Ceiling) evictSuspended(
	ctx context.Context,
) {
	for _, cand := range c.oldestFirst() {
		if c.underCeiling() {
			return
		}
		if cand.state == entry.Suspended {
			c.life.Evict(ctx, cand.ent)
		}
	}
}
