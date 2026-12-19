package stream

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/frame"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/wire"
)

type Stream struct {
	reg      *registry.Registry
	restorer Restorer
	detacher Detacher
	themer   Themer
}

func New(
	reg *registry.Registry,
	restorer Restorer,
	detacher Detacher,
	themer Themer,
) *Stream {
	return &Stream{reg: reg, restorer: restorer, detacher: detacher, themer: themer}
}

func (st *Stream) Attach(
	ctx context.Context,
	sessionID string,
	reader wire.Reader,
	writer wire.Writer,
) error {
	ent, ok := st.reg.Lookup(sessionID)
	if !ok {
		return fmt.Errorf("terminal: attach: %w: %s", domain.ErrTerminalSessionNotFound, sessionID)
	}
	s, frames, err := st.join(ctx, ent, sessionID)
	if err != nil {
		return refuse(writer, s, err)
	}
	writeDone := make(chan struct{})
	go st.writePump(writer, frames, ent, s, writeDone)
	st.readPump(ctx, reader, s)
	s.Detach(frames)
	<-writeDone
	st.detacher.OnDetach(ctx, ent, s)
	return nil
}

func (st *Stream) join(
	ctx context.Context,
	ent *entry.Entry,
	sessionID string,
) (
	s *session.Session,
	frames <-chan frame.Output,
	err error,
) {
	ent.Mu.Lock()
	defer ent.Mu.Unlock()
	if ent.State == entry.Suspended {
		effects, restoreErr := st.restorer.Restore(ctx, ent)
		lifecycle.Run(effects)
		if restoreErr != nil {
			return nil, nil, fmt.Errorf("terminal: attach: %w", restoreErr)
		}
	}
	if ent.State != entry.Live {
		return nil, nil, fmt.Errorf("terminal: attach: %w: %s", domain.ErrTerminalSessionNotFound, sessionID)
	}
	s = ent.Live()
	frames, err = s.Attach()
	if err != nil {
		return s, nil, fmt.Errorf("terminal: attach: %w", err)
	}
	return s, frames, nil
}

func refuse(
	writer wire.Writer,
	s *session.Session,
	cause error,
) error {
	if s == nil {
		return cause
	}
	return errors.Join(cause, writeExit(writer, s.ExitCode()), writer.Close())
}

func exitStatus(
	ent *entry.Entry,
	s *session.Session,
) (
	code int,
	exited bool,
) {
	select {
	case <-s.Done():
	default:
		return 0, false
	}
	ent.Mu.Lock()
	suspended := ent.State == entry.Suspended
	ent.Mu.Unlock()
	return s.ExitCode(), !suspended
}
