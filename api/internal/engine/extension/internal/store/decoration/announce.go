package decoration

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func (s *Store) announce(
	ctx context.Context,
	session Session,
	space string,
	change Change,
) error {
	payload, err := json.Marshal(change)
	if err != nil {
		return fmt.Errorf("decoration: encode change: %w", err)
	}
	fact := event.Fact{
		Name:    event.DecorationsChanged,
		Space:   space,
		Payload: payload,
	}
	if err = s.emitter.Emit(ctx, session.Native, fact); err != nil {
		return fmt.Errorf("decoration: emit change %s: %w", space, err)
	}
	return nil
}
