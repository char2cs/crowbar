package internal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

const (
	brokerRunDir = "run/broker"
	runDirMode   = 0o700
)

func openBroker(
	_ context.Context,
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
	opened, err := broker.New(os.Environ(), broker.DefaultLimits(), broker.SystemClock(), runDir, e.Home.Root(),
		&http.Client{}, broker.SystemBackend(), e.Logger)
	if err != nil {
		return stack.Layers{}, nil, errors.Join(fmt.Errorf("broker: %w", err), state.Close())
	}
	in.State, in.Broker = state, opened
	return in, func(context.Context) error { return state.Close() }, nil
}
