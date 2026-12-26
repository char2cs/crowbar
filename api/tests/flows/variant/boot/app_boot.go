package boot

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/health"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	domainboot "github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
)

const (
	EnvLostStreams = "CROWBAR_TESTHOOKS_LOST_STREAMS"
	socketSuffix   = ".sock"
	hooksSuffix    = ".hook"
)

type AppBoot struct {
	launch desk.Launcher
	shell  desk.Shell
}

func NewAppBoot(
	launch desk.Launcher,
) *AppBoot {
	return &AppBoot{launch: launch}
}

func (a *AppBoot) Start(
	ctx context.Context,
	spec engine.Spec,
) (
	started domainboot.Engine,
	err error,
) {
	env := maps.Clone(spec.Env)
	delete(env, sandbox.EnvPath)
	shell, stop, err := a.launch(ctx, env, spec.Home)
	if err != nil {
		return nil, fmt.Errorf("start app engine: %w", err)
	}
	address, err := engine.Develop(ctx, spec.Binary.Path, spec.Home, nil)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("start app engine: %w", err), stop(ctx))
	}
	if spec.Version == daemon.V1 {
		address = strings.TrimSuffix(address, socketSuffix) + hooksSuffix
	}
	monitor, err := health.NewHealth(address, spec.Version, spec.Timeouts.Poll)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("start app engine: %w", err), stop(ctx))
	}
	a.shell = shell
	return &appEngine{address: address, monitor: monitor, timeout: spec.Timeouts.Health, stop: stop}, nil
}

func (a *AppBoot) Shell() desk.Shell {
	return a.shell
}
