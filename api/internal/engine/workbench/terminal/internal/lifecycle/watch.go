package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

func (l *Lifecycle) Watch(
	ctx context.Context,
	ent *entry.Entry,
	s *session.Session,
) {
	go l.reap(context.WithoutCancel(ctx), ent, s)
}

func (l *Lifecycle) reap(
	ctx context.Context,
	ent *entry.Entry,
	s *session.Session,
) {
	defer l.reaps.Done()
	defer safego.Recover("terminal.reap")
	<-s.Done()
	ent.Mu.Lock()
	var effects []func()
	if ent.State == entry.Live && ent.Live() == s {
		effects = l.End(ctx, ent, entry.Exited, s.ExitCode())
	}
	ent.Mu.Unlock()
	Run(effects)
}
