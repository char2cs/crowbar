package finish

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type finishing struct {
	store       ledgerport.Ledger
	byThread    func(threadID string) (runner model.Runner, ok bool)
	descriptors supplier.Descriptors
	screens     Screens
}

func New(
	store ledgerport.Ledger,
	byThread func(threadID string) (runner model.Runner, ok bool),
	descriptors supplier.Descriptors,
	screens Screens,
) Finish {
	return &finishing{store: store, byThread: byThread, descriptors: descriptors, screens: screens}
}

func (f *finishing) Owed(
	ctx context.Context,
	threadID string,
) bool {
	d, sessionID, handed, err := f.handed(ctx, threadID)
	return err == nil && handed && f.screens.AtWork(d, sessionID)
}

func (f *finishing) Await(
	ctx context.Context,
	threadID string,
) error {
	d, sessionID, handed, err := f.handed(ctx, threadID)
	if err != nil || !handed {
		return err
	}
	err = f.screens.AwaitRest(ctx, d, sessionID)
	if err != nil && !errors.Is(err, terminal.ErrSessionNotFound) {
		return fmt.Errorf("lifecycle: await what the CLI was handed: %w", err)
	}
	return nil
}

func (f *finishing) handed(
	ctx context.Context,
	threadID string,
) (
	d *spawn.AliasDescriptor,
	sessionID string,
	handed bool,
	err error,
) {
	st, err := f.store.State(ctx, threadID)
	if err != nil {
		return nil, "", false, fmt.Errorf("lifecycle: what the CLI was handed: %w", err)
	}
	runner, live := f.byThread(threadID)
	inTerminal := live && runner.TerminalSession != ""
	if !inTerminal || len(st.JoinedPrompts()) == 0 {
		return nil, "", false, nil
	}
	d, err = f.descriptors.Get(ctx, runner.ProviderID)
	if err != nil {
		return nil, "", false, fmt.Errorf("lifecycle: what the CLI was handed: %w", err)
	}
	return d, runner.TerminalSession, true, nil
}
