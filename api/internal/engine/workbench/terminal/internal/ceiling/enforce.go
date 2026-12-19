package ceiling

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/lifecycle"
)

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
