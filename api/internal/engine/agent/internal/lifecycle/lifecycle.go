package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/conn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/workdir"
)

func New(
	deps Deps,
) (
	Spawn,
	error,
) {
	if err := bound(deps); err != nil {
		return Spawn{}, err
	}
	shared := pieces{
		abandon:  abandon.NewAbandon(deps.Conns, deps.Injections, deps.Surfaces, deps.Dirs).Abandon,
		divide:   workdir.NewRunnerDivider(deps.Ledger).Divide,
		teardown: abandon.NewTeardown(deps.Terminal, deps.Conns).Teardown,
	}
	transport := newTransport(deps, shared)
	watch := conn.NewApiserveWatch(deps.Conns)
	return Spawn{Runner: newRunner(deps, shared, transport, watch.Exit), Transport: transport, Watch: watch.Exit}, nil
}
