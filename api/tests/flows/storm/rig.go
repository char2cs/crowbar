package storm

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/provider"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/fault/arm"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/fault/crash"
)

const (
	loginProfile  = ".profile"
	profileFormat = "export PATH=%s\n"
	profileMode   = 0o600
	envShell      = "SHELL"
	loginShell    = "/bin/sh"
)

var ErrNoAddress = errors.New("storm: the running engine does not report an address")

type Rig struct {
	guard    sync.RWMutex
	host     *boot.Host
	bindings *binding.Binding
	workdir  string
	home     string
}

func Start(
	ctx context.Context,
	config Config,
) (
	rig *Rig,
	err error,
) {
	bindings, err := binding.Load(config.Tables)
	if err != nil {
		return nil, fmt.Errorf("start rig: %w", err)
	}
	home, err := sandbox.NewHome(ctx, config.Workdir, config.Binary.Path)
	if err != nil {
		return nil, fmt.Errorf("start rig: %w", err)
	}
	env, err := engineEnv(config, home.Root)
	if err != nil {
		return nil, err
	}
	spec := engine.Spec{
		Binary:   config.Binary,
		Home:     home,
		Env:      env,
		Version:  daemon.V1,
		Timeouts: engine.DefaultTimeouts(),
		Fakes:    provider.FakesDir(),
	}
	host := boot.NewHost(spec, boot.StartProcess)
	if err = host.Boot(ctx); err != nil {
		return nil, fmt.Errorf("start rig: %w", err)
	}
	return &Rig{host: host, bindings: bindings, workdir: config.Workdir, home: home.Root}, nil
}

func engineEnv(
	config Config,
	homeRoot string,
) (
	env map[string]string,
	err error,
) {
	env = map[string]string{}
	if config.Path != "" {
		env[sandbox.EnvPath] = config.Path
		shell, pinErr := pinLoginPath(homeRoot, config.Path)
		if pinErr != nil {
			return nil, pinErr
		}
		env[envShell] = shell
	}
	if config.Provider == "" {
		return env, nil
	}
	isolated, err := sandbox.IsolateProvider(config.Workdir, config.Provider)
	if err != nil {
		return nil, fmt.Errorf("start rig: %w", err)
	}
	env[fake.EnvScript] = isolated.Script
	env[sandbox.EnvClaudeConfig] = isolated.ClaudeConfig
	return env, nil
}

func pinLoginPath(
	homeRoot string,
	path string,
) (
	shell string,
	err error,
) {
	profile := filepath.Join(homeRoot, loginProfile)
	if err = os.WriteFile(profile, []byte(fmt.Sprintf(profileFormat, shellQuote(path))), profileMode); err != nil {
		return "", fmt.Errorf("start rig: pin login path: %w", err)
	}
	return loginShell, nil
}

func (r *Rig) Do(
	ctx context.Context,
	request binding.Request,
) (
	response client.Response,
	err error,
) {
	address, err := r.address()
	if err != nil {
		return response, err
	}
	endpoint, err := client.NewEndpoint(address)
	if err != nil {
		return response, fmt.Errorf("rig call: %w", err)
	}
	paired := client.Local(endpoint)
	defer paired.Close()
	return paired.Do(ctx, request)
}

func (r *Rig) Resolve(
	version daemon.APIVersion,
	action string,
	args map[string]any,
) (
	binding.Request,
	error,
) {
	return r.bindings.Resolve(version, action, args)
}

func (r *Rig) Kill(
	ctx context.Context,
) error {
	r.guard.Lock()
	defer r.guard.Unlock()
	if err := crash.NewKill9(r.host, nil, boot.KillGroup, 0).Inject(ctx, ""); err != nil {
		return fmt.Errorf("rig kill: %w", err)
	}
	if err := crash.NewRestart(r.host).Inject(ctx, ""); err != nil {
		return fmt.Errorf("rig kill: restart: %w", err)
	}
	return nil
}

func (r *Rig) Advance(
	ctx context.Context,
	by time.Duration,
) error {
	return arm.NewEngineClock(r.address).Advance(ctx, by)
}

func (r *Rig) Healthy(
	ctx context.Context,
) error {
	r.guard.RLock()
	current, err := r.host.Current()
	r.guard.RUnlock()
	if err != nil {
		return fmt.Errorf("rig health: %w", err)
	}
	return current.WaitHealthy(ctx)
}

func (r *Rig) Stop(
	ctx context.Context,
) error {
	return r.host.Stop(ctx)
}

func (r *Rig) address() (
	address string,
	err error,
) {
	r.guard.RLock()
	defer r.guard.RUnlock()
	current, err := r.host.Current()
	if err != nil {
		return "", fmt.Errorf("rig address: %w", err)
	}
	located, ok := current.(addressed)
	if !ok {
		return "", fmt.Errorf("rig address: %T: %w", current, ErrNoAddress)
	}
	return located.Address(), nil
}

func (r *Rig) Home() string {
	return r.home
}

func (r *Rig) Endpoint() (
	endpoint client.Endpoint,
	err error,
) {
	address, err := r.address()
	if err != nil {
		return endpoint, err
	}
	if endpoint, err = client.NewEndpoint(address); err != nil {
		return endpoint, fmt.Errorf("rig endpoint: %w", err)
	}
	return endpoint, nil
}

func shellQuote(
	value string,
) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
