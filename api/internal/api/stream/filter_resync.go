package stream

import "github.com/char2cs/crowbar/api/internal/domain/event"

const resyncFact = event.Name("resync")

func (f *Filter) Resync(
	fact event.Fact,
) (
	frames []event.Frame,
) {
	if fact.Name != resyncFact {
		return nil
	}
	name := Scope{Kind: ScopeSpace, Key: fact.Space}.String()
	if !f.Holds(name) {
		return nil
	}
	f.Release(name)
	return []event.Frame{event.Closed(name, event.ReasonResync, nil)}
}
