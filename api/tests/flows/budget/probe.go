package budget

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
)

const (
	restarts       = 20
	footersPerRun  = 5
	installs       = 20
	activationDir  = "activation"
	installDirFmt  = "install-%d"
	extensionsPath = "/v1/extensions"
	installPathKey = "path"
)

type Probe struct {
	config limit.Config
	root   string
}

func NewProbe(
	config limit.Config,
	root string,
) Probe {
	return Probe{config: config, root: root}
}

func (p Probe) Run(
	ctx context.Context,
) (
	results Results,
	err error,
) {
	if results.Cold, results.Slot, err = p.activation(ctx); err != nil {
		return Results{}, err
	}
	if results.Install, err = p.install(ctx); err != nil {
		return Results{}, err
	}
	return results, nil
}

func (p Probe) spec(
	home sandbox.Home,
) engine.Spec {
	return engine.Spec{
		Binary:   p.config.Binary,
		Home:     home,
		Version:  daemon.V1,
		Timeouts: engine.DefaultTimeouts(),
	}
}

func (p Probe) activation(
	ctx context.Context,
) (
	cold limit.Samples,
	slot limit.Samples,
	err error,
) {
	home, err := sandbox.NewHome(ctx, filepath.Join(p.root, activationDir), p.config.Binary.Path)
	if err != nil {
		return nil, nil, fmt.Errorf("activation: %w", err)
	}
	repo, err := stage.BuildRepo(ctx, p.root, stage.RepoSpec{Commits: 1})
	if err != nil {
		return nil, nil, fmt.Errorf("activation: %w", err)
	}
	spec := p.spec(home)
	where, err := p.seed(ctx, spec, repo.Path)
	if err != nil {
		return nil, nil, err
	}
	for range restarts {
		first, rest, runErr := p.footerRun(ctx, spec, where)
		if runErr != nil {
			return nil, nil, runErr
		}
		cold = append(cold, first)
		slot = append(slot, rest...)
	}
	return cold, slot, nil
}

func (p Probe) seed(
	ctx context.Context,
	spec engine.Spec,
	repo string,
) (
	where session.Target,
	err error,
) {
	open, err := session.OpenSession(ctx, spec)
	if err != nil {
		return session.Target{}, fmt.Errorf("seed: %w", err)
	}
	where, err = session.CreateTarget(ctx, open, repo)
	return where, errors.Join(err, open.Close(ctx))
}

func (p Probe) footerRun(
	ctx context.Context,
	spec engine.Spec,
	where session.Target,
) (
	first time.Duration,
	rest limit.Samples,
	err error,
) {
	open, err := session.OpenSession(ctx, spec)
	if err != nil {
		return 0, nil, fmt.Errorf("footer run: %w", err)
	}
	defer func() { err = errors.Join(err, open.Close(ctx)) }()
	if first, err = open.Timed(ctx, where.FooterRequest()); err != nil {
		return 0, nil, fmt.Errorf("footer run: first call: %w", err)
	}
	for range footersPerRun {
		elapsed, callErr := open.Timed(ctx, where.FooterRequest())
		if callErr != nil {
			return 0, nil, fmt.Errorf("footer run: %w", callErr)
		}
		rest = append(rest, elapsed)
	}
	return first, rest, nil
}

func (p Probe) install(
	ctx context.Context,
) (
	compile limit.Samples,
	err error,
) {
	for index := range installs {
		elapsed, runErr := p.installOnce(ctx, index)
		if runErr != nil {
			return nil, runErr
		}
		compile = append(compile, elapsed)
	}
	return compile, nil
}

func (p Probe) installOnce(
	ctx context.Context,
	index int,
) (
	elapsed time.Duration,
	err error,
) {
	home, err := sandbox.NewHome(ctx, filepath.Join(p.root, fmt.Sprintf(installDirFmt, index)), p.config.Binary.Path)
	if err != nil {
		return 0, fmt.Errorf("install: %w", err)
	}
	open, err := session.OpenSession(ctx, p.spec(home))
	if err != nil {
		return 0, fmt.Errorf("install: %w", err)
	}
	defer func() { err = errors.Join(err, open.Close(ctx)) }()
	body, err := json.Marshal(map[string]string{installPathKey: p.config.Package})
	if err != nil {
		return 0, fmt.Errorf("install: %w", err)
	}
	start := time.Now()
	if _, err = open.Call(ctx, binding.Request{Method: http.MethodPost, Path: extensionsPath, Body: body}); err != nil {
		return 0, fmt.Errorf("install: %w", err)
	}
	return time.Since(start), nil
}
