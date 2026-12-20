package pool

import (
	"context"
	domaintrace "github.com/char2cs/crowbar/api/internal/domain/trace"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/seat"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/report"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/trace"
)

type Pool interface {
	Call(ctx context.Context, lane Lane, export string, args ...any) (results []any, err error)
	Serve(ctx context.Context, lane Lane, export string, args ...any) (results []any, err error)
	Exclusive(ctx context.Context, run func(ctx context.Context) error) (err error)
	FailCall(ctx context.Context, id domaintrace.ID, reason string) (err error)
	Background(ctx context.Context, target string, export string, args ...any) (results []any, err error)
	Close(ctx context.Context) (err error)
	Stats() (stats Stats)
}

func New(
	opener instance.Opener,
	clock clock.Sleeper,
	reporter report.Reporter,
) Pool {
	return &instances{opener: opener, clock: clock, reporter: reporter, jobs: map[string]*job{}, cancels: trace.NewCancels()}
}

type job struct {
	export  string
	args    []any
	done    chan struct{}
	results []any
	err     error
}

type Lane = seat.Lane

const (
	Slot       = seat.Slot
	User       = seat.User
	Background = seat.Background
)

type Overflow int

const (
	Queue Overflow = iota
	Refuse
)

type Stats = seat.Stats
