package decoration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persistport"
)

type announcements []event.Signal

func (a *announcements) add(
	space string,
	revision uint64,
) {
	*a = append(*a, event.Signal{
		Name:     event.DecorationsChanged,
		Target:   space,
		Revision: revision,
	})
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
