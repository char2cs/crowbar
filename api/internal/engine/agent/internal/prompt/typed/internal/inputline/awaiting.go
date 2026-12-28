package inputline

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

const defaultPatience = 5 * time.Second

var (
	errCovered  = errors.New("a dialog covers the input line")
	errNotTaken = errors.New("the text stayed on the input line")
)

type awaiting struct {
	deps Deps
}

func New(
	deps Deps,
) Line {
	return &awaiting{deps: deps}
}

func (a *awaiting) Free(
	ctx context.Context,
	sessionID string,
	d *mapping.AliasDescriptor,
) error {
	patient, cancel := context.WithTimeout(ctx, a.patience())
	defer cancel()
	free := false
	err := a.deps.Await(patient, sessionID, func(screen terminal.ScreenState) bool {
		free = a.deps.Free(d, screen)
		return free || a.deps.Drafted(d, screen) || a.deps.Covered(d, screen)
	})
	if ctx.Err() != nil {
		return fmt.Errorf("prompt: send: await the input line: %w", err)
	}
	if err != nil || !free {
		return submission.ErrNotTypeable
	}
	return nil
}

func (a *awaiting) Submit(
	ctx context.Context,
	sessionID string,
	d *mapping.AliasDescriptor,
) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), a.patience())
	defer cancel()
	if err := a.shown(ctx, sessionID, d); err != nil {
		return err
	}
	if err := a.deps.Terminal.Write(ctx, sessionID, a.deps.Submit(d)); err != nil {
		return err
	}
	return a.taken(ctx, sessionID, d)
}

func (a *awaiting) shown(
	ctx context.Context,
	sessionID string,
	d *mapping.AliasDescriptor,
) error {
	drafted := false
	err := a.deps.Await(ctx, sessionID, func(screen terminal.ScreenState) bool {
		drafted = a.deps.Drafted(d, screen)
		return drafted || a.deps.Covered(d, screen)
	})
	if err == nil && !drafted {
		return errCovered
	}
	return err
}

func (a *awaiting) taken(
	ctx context.Context,
	sessionID string,
	d *mapping.AliasDescriptor,
) error {
	left := true
	err := a.deps.Await(ctx, sessionID, func(screen terminal.ScreenState) bool {
		left = a.deps.Drafted(d, screen)
		return a.deps.Free(d, screen) || a.deps.Covered(d, screen)
	})
	if left {
		return cmp.Or(err, errNotTaken)
	}
	return nil
}

func (a *awaiting) patience() time.Duration {
	return cmp.Or(a.deps.Patience, defaultPatience)
}
