package continuation

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
)

type Table interface {
	Await(ctx context.Context, id string, limit time.Duration) ([]byte, error)
	Pending(owner domain.ExtensionID, timeout time.Duration, onTimeout []byte, topic string) string
	List(owner domain.ExtensionID, topic string) (ids []string)
	Complete(owner domain.ExtensionID, id string, value []byte) error
	Fail(owner domain.ExtensionID, id string, reason string) error
	Disable(owner domain.ExtensionID, name string)
	Shutdown()
}

func New(
	clock clock.Clock,
) Table {
	return &ledger{clock: clock, waits: map[string]*wait{}}
}

var ErrOff = problem.New(problem.Unavailable, "extension is off")

type Off struct {
	Extension string
}

func (e Off) Error() string { return e.Extension + " is off" }

func (e Off) Unwrap() error { return ErrOff }
