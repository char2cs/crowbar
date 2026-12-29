package finish

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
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
	st, err := f.store.State(ctx, threadID)
	return err == nil && f.Owes(ctx, threadID, st)
}

func (f *finishing) Owes(
	ctx context.Context,
	threadID string,
	st ledger.State,
) bool {
	d, sessionID, handed, err := f.handed(ctx, threadID, st)
	return err == nil && handed && f.screens.AtWork(d, sessionID)
}

func (f *finishing) Await(
	ctx context.Context,
	threadID string,
) error {
	st, err := f.store.State(ctx, threadID)
	if err != nil {
		return fmt.Errorf("lifecycle: what the CLI was handed: %w", err)
	}
	d, sessionID, handed, err := f.handed(ctx, threadID, st)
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
	st ledger.State,
) (
	d *spawn.AliasDescriptor,
	sessionID string,
	handed bool,
	err error,
) {
	runner, live := f.byThread(threadID)
	inTerminal := live && runner.TerminalSession != ""
	if !inTerminal || !outstanding(st, runner.ID) {
		return nil, "", false, nil
	}
	d, err = f.descriptors.Get(ctx, runner.ProviderID)
	if err != nil {
		return nil, "", false, fmt.Errorf("lifecycle: what the CLI was handed: %w", err)
	}
	return d, runner.TerminalSession, true, nil
}

func outstanding(
	st ledger.State,
	runnerID string,
) bool {
	typed := func(waiting prompt.Prompt) bool {
		return waiting.RunnerID == runnerID && waiting.Delivery == prompt.DeliveryType
	}
	return len(st.JoinedPrompts()) > 0 || slices.ContainsFunc(st.PendingPrompts(), typed)
}
