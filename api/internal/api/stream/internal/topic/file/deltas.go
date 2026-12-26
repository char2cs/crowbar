package file

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/domain/document"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
)

type deltas struct {
	authority document.Authority
}

func NewDeltas(
	authority document.Authority,
) join.Deltas {
	return &deltas{authority: authority}
}

func (d *deltas) Deltas(
	_ context.Context,
	_ subscription.Scope,
	fact event.Fact,
) (
	held []topic.Delta,
	err error,
) {
	if fact.Name != event.FsChanged {
		return nil, nil
	}
	var change filechange.Event
	if err := json.Unmarshal(fact.Payload, &change); err != nil {
		return nil, fmt.Errorf("stream: decode file change %s: %w", fact.Target, err)
	}
	if change.Authority != d.authority {
		return nil, nil
	}
	data, err := json.Marshal(change)
	if err != nil {
		return nil, fmt.Errorf("stream: encode file change %s: %w", fact.Target, err)
	}
	return []topic.Delta{{Frame: wire.Frame{T: wire.FrameSignal, Kind: wire.SignalFileChange, Data: data}}}, nil
}
