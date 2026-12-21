package apiserve

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiproc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	apiTransport       = "api"
	connectOutputLimit = 64 << 10
)

var ErrAPITransportNotDeclared = errors.New("lifecycle: provider does not declare an api transport")

type Start interface {
	Start(
		ctx context.Context,
		runnerID string,
		d *spawn.AliasDescriptor,
		tctx template.Values,
	) (
		conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
		connCtx context.Context,
		err error,
	)
}

type start struct {
	cfg     spawnsite.SpawnConfig
	plan    spawnstep.SpawnSelectionPlan
	conns   registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	origins apiproc.ApiserveOrigins
	bin     port.BinPath
}

func NewStart(
	cfg spawnsite.SpawnConfig,
	plan spawnstep.SpawnSelectionPlan,
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
	origins apiproc.ApiserveOrigins,
	bin port.BinPath,
) Start {
	return &start{cfg: cfg, plan: plan, conns: conns, origins: origins, bin: bin}
}

func (s *start) Start(
	ctx context.Context,
	runnerID string,
	d *spawn.AliasDescriptor,
	tctx template.Values,
) (
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	connCtx context.Context,
	err error,
) {
	if s.cfg.NoAPITransport {
		return nil, nil, nil
	}
	origin := s.origins.Origin(tctx.ChatID, d.ID, tctx.RelayID)
	if apiDialed(d) {
		return s.dial(ctx, runnerID, d, tctx, origin)
	}
	steps := s.plan.APISteps(d, selection.Selection{Model: tctx.Model, Effort: tctx.Effort})
	argv, declared := spawn.APIServeArgv(d, tctx, steps)
	if !declared {
		return nil, nil, nil
	}
	return s.serve(ctx, runnerID, d, argv, origin)
}

func (s *start) serve(
	ctx context.Context,
	runnerID string,
	d *spawn.AliasDescriptor,
	argv []string,
	origin protocol.ApidriverOrigin,
) (
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	connCtx context.Context,
	err error,
) {
	process, stdio, err := apiproc.ForkApiserve(s.bin, argv)
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: api transport: start serve", "err", err, "runner_id", runnerID)
		return nil, nil, err
	}
	driver, err := startDriver(ctx, d, stdio, origin)
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: api transport: handshake", "err", err, "runner_id", runnerID)
		process.Kill()
		return nil, nil, err
	}
	conn, connCtx = s.register(runnerID, process.Kill, driver)
	return conn, connCtx, nil
}

func (s *start) dial(
	ctx context.Context,
	runnerID string,
	d *spawn.AliasDescriptor,
	tctx template.Values,
	origin protocol.ApidriverOrigin,
) (
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	connCtx context.Context,
	err error,
) {
	if err = spawn.WriteMCPFiles(d, tctx); err != nil {
		return nil, nil, fmt.Errorf("lifecycle: api transport: write the mcp files: %w", err)
	}
	endpoint := protocol.Endpoint{
		Argv: expandArgv(d.Runtime.API.Connect, tctx),
		Env:  spawn.ClearEnv(os.Environ(), d.Spawn.Env.Clear),
		Run:  connectExec(tctx.Cwd),
	}
	driver, err := protocol.StartAPIEndpoint(ctx, d, endpoint, origin)
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: api transport: connect", "err", err, "runner_id", runnerID)
		return nil, nil, err
	}
	conn, connCtx = s.register(runnerID, func() {}, driver)
	return conn, connCtx, nil
}

func (s *start) register(
	runnerID string,
	kill func(),
	driver protocol.Conn,
) (
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	connCtx context.Context,
) {
	connCtx, cancel := context.WithCancel(context.Background())
	conn = link.NewConn[protocol.Conn, *spawn.AliasDescriptor](driver, cancel, kill)
	s.conns.Set(runnerID, conn)
	return conn, connCtx
}

func startDriver(
	ctx context.Context,
	d *spawn.AliasDescriptor,
	stdio protocol.JSONRPCStdio,
	origin protocol.ApidriverOrigin,
) (
	protocol.Conn,
	error,
) {
	if d.Runtime.Transport != apiTransport && !hasAPIEventOverride(d) {
		return nil, errors.Join(ErrAPITransportNotDeclared, stdio.Close())
	}
	return protocol.StartAPIDriver(ctx, d, stdio, origin)
}

func hasAPIEventOverride(
	d *spawn.AliasDescriptor,
) bool {
	for _, event := range d.Events {
		if event.Transport == apiTransport {
			return true
		}
	}
	return false
}

func apiDialed(
	d *spawn.AliasDescriptor,
) bool {
	delivery := d.Runtime.API.Delivery
	return delivery == spawn.DescriptorAPIDeliveryWebsocket || delivery == spawn.DescriptorAPIDeliveryHTTP
}

func expandArgv(
	argv []string,
	tctx template.Values,
) (
	expanded []string,
) {
	expanded = make([]string, len(argv))
	for index, part := range argv {
		expanded[index] = spawn.Expand(part, tctx)
	}
	return expanded
}

func connectExec(
	cwd string,
) protocol.ConnectExec {
	return func(
		ctx context.Context,
		argv []string,
		environ []string,
	) (
		[]byte,
		error,
	) {
		if len(argv) == 0 {
			return nil, errors.New("lifecycle: connect: no command")
		}
		return spawn.NewRunner(spawn.RunnerOptions{
			Executable: spawn.ResolveExecutable(argv[0], environ),
			Cwd:        cwd,
			Env:        environ,
			MaxStdout:  connectOutputLimit,
			MaxStderr:  connectOutputLimit,
		}).Run(ctx, argv[1:])
	}
}
