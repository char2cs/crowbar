package serve

import (
	"context"
	"errors"
	"strconv"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/cmd/internal/environment"

	hermesfake "github.com/char2cs/crowbar/api/tests/flows/fake/hermes"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/ambient"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/peer"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

const (
	exitClean   = 0
	exitFailure = 2
	verbGateway = "gateway"
	verbAttach  = "attach"
	verbRun     = "run"
)

func Run(
	ctx context.Context,
	env environment.Environment,
) int {
	switch {
	case isCommand(env.Args, verbAttach):
		return attach(ctx, env)
	case isCommand(env.Args, verbRun):
		return serve(ctx, env)
	}
	return exitFailure
}

func serve(
	ctx context.Context,
	env environment.Environment,
) int {
	selected, err := script.FromEnv(env.Lookup)
	if err != nil {
		return exitFailure
	}
	ctx, release := withOwner(ctx, env)
	defer release()
	deps := ambient.Deps{Sleep: ambient.ClockSleep, Exit: env.Exit, Spawn: peer.ExecSpawn}
	gateway, err := hermesfake.NewGateway(ctx, selected, deps)
	if err != nil {
		return exitFailure
	}
	if err = gateway.Announce(env.Stdout); err == nil {
		<-ctx.Done()
	}
	if err = errors.Join(err, gateway.Close()); err != nil {
		return exitFailure
	}
	return exitClean
}

func isCommand(
	args []string,
	verb string,
) bool {
	return len(args) >= 2 && args[0] == verbGateway && args[1] == verb
}

func withOwner(
	ctx context.Context,
	env environment.Environment,
) (
	context.Context,
	context.CancelFunc,
) {
	raw, found := env.Lookup(envOwner)
	owner, err := strconv.Atoi(raw)
	if !found || err != nil {
		return context.WithCancel(ctx)
	}
	return untilOwnerExits(ctx, owner)
}
