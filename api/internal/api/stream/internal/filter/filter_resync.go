package filter

import (
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func (f *scopes) Resync(
	fact event.Fact,
) (
	frames []event.Frame,
) {
	if fact.Name != event.Resync {
		return nil
	}
	name := scope.Scope{Kind: scope.Space, Key: fact.Space}.String()
	if !f.Holds(name) {
		return nil
	}
	f.Release(name)
	return []event.Frame{event.Closed(name, event.ReasonResync, nil)}
}
