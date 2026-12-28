package composer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modelterminal "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type reading struct {
	terminal terminalport.ScreenReader
}

func NewReader(
	terminal terminalport.ScreenReader,
) Reader {
	return &reading{terminal: terminal}
}

func (r *reading) Screen(
	sessionID string,
) (
	modelterminal.ScreenState,
	error,
) {
	return r.terminal.ScreenState(sessionID)
}

func (r *reading) Await(
	ctx context.Context,
	sessionID string,
	ready func(modelterminal.ScreenState) bool,
) error {
	return r.terminal.AwaitScreen(ctx, sessionID, ready)
}

func (r *reading) AtWork(
	d *mapping.AliasDescriptor,
	sessionID string,
) bool {
	screen, err := r.terminal.ScreenState(sessionID)
	return err == nil && AtWork(d, screen)
}

func (r *reading) AwaitRest(
	ctx context.Context,
	d *mapping.AliasDescriptor,
	sessionID string,
) error {
	return r.terminal.AwaitScreen(ctx, sessionID, func(screen modelterminal.ScreenState) bool {
		return !AtWork(d, screen)
	})
}
