package thread

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
)

const stepTimeout = 30 * time.Second

type scene struct {
	open     session.Session
	where    session.Target
	provider session.Provider
}

func (s scene) awaitRecord(
	ctx context.Context,
	what string,
	needle string,
	look func(string) (time.Time, bool, error),
) (
	at time.Time,
	err error,
) {
	err = session.Until(ctx, what, func(
		context.Context,
	) (
		found bool,
		lookErr error,
	) {
		at, found, lookErr = look(needle)
		return found, lookErr
	})
	return at, err
}
