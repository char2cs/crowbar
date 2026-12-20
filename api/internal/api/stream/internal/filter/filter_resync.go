package filter

import (
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

func (f *Filter) Resync(
	fact event.Fact,
) (
	frames []wire.Frame,
) {
	if fact.Name != event.Resync {
		return nil
	}
	name := scope.Scope{Kind: scope.Space, Key: fact.Space}.String()
	if !f.Holds(name) {
		return nil
	}
	f.Release(name)
	return []wire.Frame{wire.Closed(name, wire.ReasonResync, nil)}
}
