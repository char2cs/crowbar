package filter

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
)

func (f *Filter) Resync(
	fact event.Fact,
) (
	frames []wire.Frame,
) {
	for _, scope := range stale(fact) {
		name := scope.String()
		if !f.Holds(name) {
			continue
		}
		f.Release(name)
		frames = append(frames, wire.Closed(name, wire.ReasonResync, nil))
	}
	return frames
}

func stale(
	fact event.Fact,
) (
	scopes []subscription.Scope,
) {
	if fact.Name == event.Resync {
		return []subscription.Scope{{Kind: subscription.Space, Key: fact.Space}}
	}
	if !lookAgain(fact) {
		return nil
	}
	return []subscription.Scope{
		{Kind: subscription.Files, Key: fact.Target},
		{Kind: subscription.Doc, Key: fact.Target},
	}
}

func lookAgain(
	fact event.Fact,
) bool {
	if fact.Name != event.FsChanged {
		return false
	}
	var change filechange.Event
	return json.Unmarshal(fact.Payload, &change) == nil && change.Authority == ""
}
