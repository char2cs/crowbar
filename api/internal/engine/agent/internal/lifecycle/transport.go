package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiproc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve/startup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/conn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Transport interface {
	ForSurface(
		ctx context.Context,
		runnerID string,
		d *spawn.AliasDescriptor,
		tctx template.Values,
		resumeContext string,
		storedSurface string,
	) (
		attachArgv []string,
		err error,
	)
	AttachArgv(
		d *spawn.AliasDescriptor,
		tctx template.Values,
	) []string
}

func newTransport(
	deps Deps,
	shared pieces,
) apiserve.Transport {
	return apiserve.NewTransport(
		startup.NewStart(deps.Config, deps.Plan, deps.Conns, deps.Origin, forkApiserve(deps.BinPath)),
		startup.NewSession(deps.Conns, deps.Losses),
		relay.NewPump(deps.Hook, deps.Await, deps.Agents, conn.NewLossHandler(deps.Conns).Lost),
		deps.Plan,
		shared.divide,
	)
}

func forkApiserve(
	bin port.BinPath,
) func([]string) (func(), protocol.JSONRPCStdio, error) {
	return func(
		argv []string,
	) (
		func(),
		protocol.JSONRPCStdio,
		error,
	) {
		return apiproc.ForkApiserve(bin, argv)
	}
}
