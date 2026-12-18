package lifecycle

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnFork struct {
	terminal port.Terminal
	conns    *RunnerConns
	live     *RunnerLive
	exits    RunnerExits
	abandon  *SpawnAbandon
	teardown *SpawnTeardown
	push     *ApiservePush
	watch    *ApiserveWatch
	losses   *ResumeLosses
}

func NewSpawnFork(
	terminal port.Terminal,
	conns *RunnerConns,
	live *RunnerLive,
	exits RunnerExits,
	abandon *SpawnAbandon,
	teardown *SpawnTeardown,
	push *ApiservePush,
	watch *ApiserveWatch,
	losses *ResumeLosses,
) *SpawnFork {
	return &SpawnFork{
		terminal: terminal, conns: conns, live: live, exits: exits, abandon: abandon, teardown: teardown,
		push: push, watch: watch, losses: losses,
	}
}

func (f *SpawnFork) Run(
	ctx context.Context,
	req SpawnForkRequest,
	attachArgv []string,
) (
	terminalSessionID string,
	carried selection.Selection,
	err error,
) {
	if _, connected := f.conns.Get(req.RunnerID); connected && len(attachArgv) == 0 {
		return "", req.APISelection, f.adopt(ctx, req)
	}
	terminalSessionID, err = f.forkCLI(ctx, req)
	if err != nil || len(attachArgv) == 0 {
		return terminalSessionID, req.ArgvSelection, err
	}
	if err = f.carry(ctx, req); err != nil {
		return "", req.APISelection, f.teardown.Teardown(ctx, req.ThreadID, req.RunnerID, terminalSessionID, err)
	}
	return terminalSessionID, req.APISelection, nil
}

func (f *SpawnFork) forkCLI(
	ctx context.Context,
	req SpawnForkRequest,
) (
	string,
	error,
) {
	onExit := f.exits.OnExit(req.Site.Home, req.RunnerID, req.Site.TmpDir, req.Resume)
	sessionID, err := f.terminal.CreateCommand(ctx, req.SpaceID, req.Site.WorkDir, req.Argv, req.Env, onExit)
	if err == nil {
		return sessionID, nil
	}
	f.abandon.Abandon(ctx, req.RunnerID, req.Site)
	if errors.Is(err, port.ErrTerminalCommandNotFound) {
		return "", fmt.Errorf("%w: %s", port.ErrTerminalCommandNotFound, req.ProviderID)
	}
	return "", fmt.Errorf("lifecycle: spawn runner: create command: %w", err)
}

func (f *SpawnFork) adopt(
	ctx context.Context,
	req SpawnForkRequest,
) error {
	if !f.watchExit(req) {
		f.abandon.Abandon(ctx, req.RunnerID, req.Site)
		return errors.New("lifecycle: spawn runner: api connection vanished before its exit could be watched")
	}
	if err := f.carry(ctx, req); err != nil {
		f.abandon.Abandon(ctx, req.RunnerID, req.Site)
		return err
	}
	return nil
}

func (f *SpawnFork) watchExit(
	req SpawnForkRequest,
) bool {
	onExit := f.exits.OnExit(req.Site.Home, req.RunnerID, req.Site.TmpDir, ResumeWatch{})
	return f.watch.Exit(req.RunnerID, func(lost string) {
		if lost != "" {
			f.live.NoteCause(req.RunnerID, lost)
		}
		onExit(0, "")
	})
}

func (f *SpawnFork) carry(
	ctx context.Context,
	req SpawnForkRequest,
) error {
	if req.PromptMessage == "" {
		return nil
	}
	conn, ok := f.conns.Get(req.RunnerID)
	if !ok {
		return ErrSpawnPromptUndeliverable
	}
	_, _, err := f.push.Push(ctx, req.RunnerID, conn.Template.Session, conn.Template.Cwd, req.PromptMessage)
	if err == nil {
		return nil
	}
	carrier := session.Runner{ID: req.RunnerID, ProviderID: req.ProviderID}
	f.losses.LoseAPI(ctx, req.ThreadID, carrier, conn.Template.Session, err)
	return fmt.Errorf("%w: %w", ErrSpawnPromptUndeliverable, err)
}
