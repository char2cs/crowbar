package fault

import (
	"context"
	"errors"
	"fmt"
)

var ErrAppOwnedEngine = errors.New("fault: the app owns the engine, so it cannot be killed, restarted or corrupted")

type refusal struct {
	reason error
}

func NewRefusal(
	reason error,
) Handler {
	return refusal{reason: reason}
}

func (r refusal) Inject(
	_ context.Context,
	on string,
) error {
	return fmt.Errorf("inject on %q: %w", on, r.reason)
}
