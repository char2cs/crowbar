package storm

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

var ErrNoAddress = errors.New("storm: the running engine does not report an address")

type Config struct {
	Binary   engine.Binary
	Tables   fs.FS
	Workdir  string
	Path     string
	Provider string
}

type Rig struct {
	guard    sync.RWMutex
	host     *fault.Host
	bindings *binding.Binding
	workdir  string
	home     string
}

type addressed interface {
	Address() string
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
	home, err := engine.NewHome(config.Workdir)
	if err != nil {
		return nil, fmt.Errorf("start rig: %w", err)
	}
	env, err := engineEnv(config)
	if err != nil {
		return nil, err
	}
	spec := engine.Spec{
		Binary:   config.Binary,
		Home:     home,
		Env:      env,
		Version:  engine.V1,
		Timeouts: engine.DefaultTimeouts(),
		Fakes:    engine.FakesDir(),
	}
	host := fault.NewHost(spec, fault.StartProcess)
	if err = host.Boot(ctx); err != nil {
		return nil, fmt.Errorf("start rig: %w", err)
	}
	return &Rig{host: host, bindings: bindings, workdir: config.Workdir, home: home.Root}, nil
}

func engineEnv(
	config Config,
) (
	env map[string]string,
	err error,
) {
	env = map[string]string{}
	if config.Path != "" {
		env[engine.EnvPath] = config.Path
	}
	if config.Provider == "" {
		return env, nil
	}
	isolated, err := engine.IsolateProvider(config.Workdir, config.Provider)
	if err != nil {
		return nil, fmt.Errorf("start rig: %w", err)
	}
	env[script.EnvScript] = isolated.Script
	env[engine.EnvClaudeConfig] = isolated.ClaudeConfig
	return env, nil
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
	version engine.APIVersion,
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
	if err := fault.NewKill9(r.host, nil, fault.KillGroup, 0).Inject(ctx, ""); err != nil {
		return fmt.Errorf("rig kill: %w", err)
	}
	if err := fault.NewRestart(r.host).Inject(ctx, ""); err != nil {
		return fmt.Errorf("rig kill: restart: %w", err)
	}
	return nil
}

func (r *Rig) Advance(
	ctx context.Context,
	by time.Duration,
) error {
	return fault.NewEngineClock(r.address).Advance(ctx, by)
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

func (r *Rig) Watch(
	ctx context.Context,
	scopes []string,
) (
	feed Feed,
	err error,
) {
	endpoint, err := r.Endpoint()
	if err != nil {
		return nil, err
	}
	request, err := r.bindings.Resolve(engine.V1, "stream.open", nil)
	if err != nil {
		return nil, fmt.Errorf("rig watch: %w", err)
	}
	return openEvents(ctx, endpoint, request, filepath.Join(r.workdir, uuid.NewString()+captureSuffix), scopes)
}
