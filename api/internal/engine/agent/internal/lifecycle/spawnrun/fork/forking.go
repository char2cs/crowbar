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

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type forking struct {
	terminal  terminalport.Host
	conns     registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	live      table.Table[runnerexit.Exit]
	exits     runnerdep.Exits
	abandon   func(ctx context.Context, runnerID string, site environment.Paths)
	teardown  func(ctx context.Context, threadID, runnerID, terminalSessionID string, cause error) error
	push      func(ctx context.Context, runnerID, sessionID, cwd, text string) (usedSessionID string, ok bool, err error)
	watchConn func(runnerID string, onExit func(lost string)) bool
	losses    runnerdep.Losses
}

func NewFork(
	deps Deps,
) Fork {
	return &forking{
		terminal: deps.Terminal, conns: deps.Conns, live: deps.Live, exits: deps.Exits, abandon: deps.Abandon, teardown: deps.Teardown,
		push: deps.Push, watchConn: deps.WatchConn, losses: deps.Losses,
	}
}

func (f *forking) Run(
	ctx context.Context,
	req flow.ForkRequest,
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
	req flow.ForkRequest,
) (
	string,
	error,
) {
	onExit := f.exits.OnExit(req.Site.Home, req.RunnerID, req.Site.TmpDir, req.Resume)
	owner := terminalport.Owner{SpaceID: req.SpaceID, ThreadID: req.ThreadID}
	sessionID, err := f.terminal.CreateCommand(ctx, owner, req.Site.WorkDir, req.Argv, req.Env, onExit)
	if err == nil {
		return sessionID, nil
	}
	f.abandon(ctx, req.RunnerID, req.Site)
	return "", notStarted(req.ProviderID, req.Argv[0], fmt.Errorf("lifecycle: spawn runner: create command: %w", err))
}

func notStarted(
	providerID string,
	program string,
	cause error,
) error {
	if refused, ok := flow.ProgramRefused(providerID, program, cause); ok {
		return refused
	}
	message := "Crowbar couldn’t start " + providerID + ". The log has the details."
	return flow.NewNotStarted(problem.AgentNotStarted, message, cause)
}

func (f *forking) adopt(
	ctx context.Context,
	req flow.ForkRequest,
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
	req flow.ForkRequest,
) bool {
	onExit := f.exits.OnExit(req.Site.Home, req.RunnerID, req.Site.TmpDir, runnerexit.ResumeWatch{})
	return f.watchConn(req.RunnerID, func(lost string) {
		if lost != "" {
			f.live.NoteCause(req.RunnerID, lost)
		}
		onExit(0, "")
	})
}

func (f *forking) carry(
	ctx context.Context,
	req flow.ForkRequest,
) error {
	if req.PromptMessage == "" {
		return nil
	}
	conn, ok := f.conns.Get(req.RunnerID)
	if !ok {
		return supplier.ErrPromptUndeliverable
	}
	_, _, err := f.push(ctx, req.RunnerID, conn.Template.Session, conn.Template.Cwd, req.PromptMessage)
	if err == nil {
		return nil
	}
	carrier := model.Runner{ID: req.RunnerID, ProviderID: req.ProviderID}
	f.losses.LoseAPI(ctx, req.ThreadID, carrier, conn.Template.Session, err)
	return fmt.Errorf("%w: %w", supplier.ErrPromptUndeliverable, err)
}
