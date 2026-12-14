package internal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
)

const (
	brokerRunDir = "run/broker"
	runDirMode   = 0o700
)

func openBroker(
	_ context.Context,
	e env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	runDir := filepath.Join(e.home.Root(), brokerRunDir)
	if err = os.MkdirAll(runDir, runDirMode); err != nil {
		return layers{}, nil, fmt.Errorf("run directory: %w", err)
	}
	state, err := os.OpenRoot(runDir)
	if err != nil {
		return layers{}, nil, fmt.Errorf("run directory: %w", err)
	}
	opened, err := broker.New(os.Environ(), broker.DefaultLimits(), broker.SystemClock(), runDir, e.home.Root(),
		&http.Client{}, broker.SystemBackend(), e.logger)
	if err != nil {
		return layers{}, nil, errors.Join(fmt.Errorf("broker: %w", err), state.Close())
	}
	in.state, in.broker = state, opened
	return in, func(context.Context) error { return state.Close() }, nil
}
