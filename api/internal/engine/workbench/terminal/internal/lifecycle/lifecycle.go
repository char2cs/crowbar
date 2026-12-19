package lifecycle

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/persist"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/reap"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/registry"
)

const NoExitCode = -1

type Lifecycle struct {
	reg   *registry.Registry
	store *persist.Persister
	reaps *reap.Tracker
	clock func() time.Time
}

func New(
	reg *registry.Registry,
	store *persist.Persister,
	reaps *reap.Tracker,
	clock func() time.Time,
) *Lifecycle {
	return &Lifecycle{reg: reg, store: store, reaps: reaps, clock: clock}
}

func Run(
	effects []func(),
) {
	for _, run := range effects {
		run()
	}
}

func screenTextOf(
	ent *entry.Entry,
) string {
	s := ent.Live()
	if s == nil {
		return ""
	}
	text, _, _ := s.ScreenText(0)
	return text
}

func (l *Lifecycle) End(
	ctx context.Context,
	ent *entry.Entry,
	to entry.State,
	exitCode int,
) (
	effects []func(),
) {
	l.reg.Unregister(ent)
	if !ent.Command {
		l.store.Discard(ctx, ent)
	}
	ent.State = to
	if onExit := ent.OnExit; onExit != nil {
		screen := screenTextOf(ent)
		effects = append(effects, func() { onExit(exitCode, screen) })
	}
	ent.OnExit = nil
	ent.Sess.Store(nil)
	ent.Blob = nil
	return effects
}
