package continuation

import (
	"context"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
)

type Table interface {
	Await(ctx context.Context, id string, limit time.Duration) ([]byte, error)
	Pending(owner extension.ID, timeout time.Duration, onTimeout []byte, topic string) string
	List(owner extension.ID, topic string) (ids []string)
	Complete(owner extension.ID, id string, value []byte) error
	Fail(owner extension.ID, id string, reason string) error
	Disable(owner extension.ID, name string)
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
