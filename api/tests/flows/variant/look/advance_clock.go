package look

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

func AdvanceClock(
	ctx context.Context,
	session stage.Session,
	by time.Duration,
) error {
	if session.Engine == nil && session.Shell.Clock == nil {
		return fmt.Errorf("advance clock: %w", desk.ErrNoShell)
	}
	if session.Engine != nil {
		if err := session.Engine.Advance(ctx, by); err != nil {
			return fmt.Errorf("advance clock: engine: %w", err)
		}
	}
	if session.Shell.Clock == nil {
		return nil
	}
	return session.Shell.Clock.Advance(ctx, by)
}
