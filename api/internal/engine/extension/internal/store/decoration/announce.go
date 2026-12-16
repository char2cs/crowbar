package decoration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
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

func (s *Store) transact(
	ctx context.Context,
	fn func(session Session, announced *announcements) error,
) error {
	var announced announcements
	err := s.atomic.Atomically(ctx, func(session Session) error {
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
