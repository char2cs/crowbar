package engine

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

const (
	brokerRunDir = "run/broker"
	runDirMode   = 0o700
)

func OpenBroker(
	ctx context.Context,
	e stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	runDir := filepath.Join(e.Home.Root(), brokerRunDir)
	if err = os.MkdirAll(runDir, runDirMode); err != nil {
		return stack.Layers{}, nil, fmt.Errorf("run directory: %w", err)
	}
	state, err := os.OpenRoot(runDir)
	if err != nil {
		return stack.Layers{}, nil, fmt.Errorf("run directory: %w", err)
	}
	transport, err := sharedTransport()
	if err != nil {
		return stack.Layers{}, nil, errors.Join(err, state.Close())
	}
	opened, err := broker.New(os.Environ(), broker.DefaultLimits(), e.Clock, runDir, e.Home.Root(),
		transport, e.Listeners, broker.SystemBackend(), e.Logger)
	if err != nil {
		return stack.Layers{}, nil, errors.Join(fmt.Errorf("broker: %w", err), state.Close())
	}
	timer, zone, closeClocks, err := openClocks(ctx, e)
	if err != nil {
		return stack.Layers{}, nil, errors.Join(fmt.Errorf("broker: %w", err), state.Close())
	}
	in.State, in.Broker, in.Alarms, in.Zone = state, opened, timer, zone
	return in, func(context.Context) error { return errors.Join(closeClocks(), state.Close()) }, nil
}

func sharedTransport() (
	transport *http.Transport,
	err error,
) {
	transport, isTransport := http.DefaultTransport.(*http.Transport)
	if !isTransport {
		return nil, errors.New("broker: the default transport was replaced")
	}
	return transport, nil
}

func openClocks(
	ctx context.Context,
	e stack.Env,
) (
	timer broker.AlarmTimer,
	zone wire.Zone,
	closer func() error,
	err error,
) {
	timer, err = e.Alarms()
	if err != nil {
		return nil, nil, nil, err
	}
	following, stop := context.WithCancel(context.WithoutCancel(ctx))
	zone, err = broker.NewZone(following, e.Logger)
	if err != nil {
		stop()
		return nil, nil, nil, errors.Join(err, timer.Close())
	}
	return timer, zone, func() error {
		stop()
		return timer.Close()
	}, nil
}
