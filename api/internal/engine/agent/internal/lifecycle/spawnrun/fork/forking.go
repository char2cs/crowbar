package fork

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnflow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type forking struct {
	terminal  port.Terminal
	conns     registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	live      table.Table[runlive.RunnerExit]
	exits     runnerdep.RunnerExits
	abandon   func(ctx context.Context, runnerID string, site spawnsite.SpawnPaths)
	teardown  func(ctx context.Context, threadID, runnerID, terminalSessionID string, cause error) error
	push      func(ctx context.Context, runnerID, sessionID, cwd, text string) (usedSessionID string, ok bool, err error)
	watchConn func(runnerID string, onExit func(lost string)) bool
	losses    runnerdep.Losses
}

func NewSpawnFork(
	terminal port.Terminal,
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
	live table.Table[runlive.RunnerExit],
	exits runnerdep.RunnerExits,
	abandon func(ctx context.Context, runnerID string, site spawnsite.SpawnPaths),
	teardown func(ctx context.Context, threadID, runnerID, terminalSessionID string, cause error) error,
	push func(ctx context.Context, runnerID, sessionID, cwd, text string) (usedSessionID string, ok bool, err error),
	watchConn func(runnerID string, onExit func(lost string)) bool,
	losses runnerdep.Losses,
) SpawnFork {
	return &forking{
		terminal: terminal, conns: conns, live: live, exits: exits, abandon: abandon, teardown: teardown,
		push: push, watchConn: watchConn, losses: losses,
	}
}

func (f *forking) Run(
	ctx context.Context,
	req spawnflow.SpawnForkRequest,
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
		return "", req.APISelection, f.teardown(ctx, req.ThreadID, req.RunnerID, terminalSessionID, err)
	}
	return terminalSessionID, req.APISelection, nil
}

func (f *forking) forkCLI(
	ctx context.Context,
	req spawnflow.SpawnForkRequest,
) (
	string,
	error,
) {
	onExit := f.exits.OnExit(req.Site.Home, req.RunnerID, req.Site.TmpDir, req.Resume)
	sessionID, err := f.terminal.CreateCommand(ctx, req.SpaceID, req.Site.WorkDir, req.Argv, req.Env, onExit)
	if err == nil {
		return sessionID, nil
	}
	f.abandon(ctx, req.RunnerID, req.Site)
	if errors.Is(err, port.ErrTerminalCommandNotFound) {
		return "", fmt.Errorf("%w: %s", port.ErrTerminalCommandNotFound, req.ProviderID)
	}
	return "", fmt.Errorf("lifecycle: spawn runner: create command: %w", err)
}

func (f *forking) adopt(
	ctx context.Context,
	req spawnflow.SpawnForkRequest,
) error {
	if !f.watchExit(req) {
		f.abandon(ctx, req.RunnerID, req.Site)
		return errors.New("lifecycle: spawn runner: api connection vanished before its exit could be watched")
	}
	if err := f.carry(ctx, req); err != nil {
		f.abandon(ctx, req.RunnerID, req.Site)
		return err
	}
	return nil
}

func (f *forking) watchExit(
	req spawnflow.SpawnForkRequest,
) bool {
	onExit := f.exits.OnExit(req.Site.Home, req.RunnerID, req.Site.TmpDir, runlive.ResumeWatch{})
	return f.watchConn(req.RunnerID, func(lost string) {
		if lost != "" {
			f.live.NoteCause(req.RunnerID, lost)
		}
		onExit(0, "")
	})
}

func (f *forking) carry(
	ctx context.Context,
	req spawnflow.SpawnForkRequest,
) error {
	if req.PromptMessage == "" {
		return nil
	}
	conn, ok := f.conns.Get(req.RunnerID)
	if !ok {
		return spawnport.ErrSpawnPromptUndeliverable
	}
	_, _, err := f.push(ctx, req.RunnerID, conn.Template.Session, conn.Template.Cwd, req.PromptMessage)
	if err == nil {
		return nil
	}
	carrier := model.Runner{ID: req.RunnerID, ProviderID: req.ProviderID}
	f.losses.LoseAPI(ctx, req.ThreadID, carrier, conn.Template.Session, err)
	return fmt.Errorf("%w: %w", spawnport.ErrSpawnPromptUndeliverable, err)
}
