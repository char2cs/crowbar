package decoration

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persistport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

type announcements []event.Signal

func (a *announcements) add(
	space string,
	revision uint64,
	change stored.Change,
) error {
	if change.Changed == nil {
		change.Changed = []stored.ChangedEntry{}
	}
	if change.Removed == nil {
		change.Removed = []subject.Key{}
	}
	payload, err := json.Marshal(change)
	if err != nil {
		return fmt.Errorf("decoration: encode change of %s: %w", space, err)
	}
	*a = append(*a, event.Signal{
		Name:     event.DecorationsChanged,
		Target:   space,
		Revision: revision,
		Payload:  payload,
	})
	return nil
}

func (s *itemStore) transact(
	ctx context.Context,
	fn func(session persistport.Session, announced *announcements) error,
) error {
	var announced announcements
	err := s.atomic.Atomically(ctx, func(session persistport.Session) error {
		announced = nil
		return fn(session, &announced)
	})
	if err != nil {
		return err
	}
	for _, sig := range announced {
		s.signals.Signal(sig)
	}
	return nil
}
