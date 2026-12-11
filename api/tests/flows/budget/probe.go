package budget

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

const (
	restarts      = 20
	footersPerRun = 5
	installs      = 20
	activationDir = "activation"
	installDirFmt = "install-%d"
	extCommand    = "ext"
	installVerb   = "install"
	jsonFlag      = "--json"
)

var ErrInstallFailed = errors.New("budget: crowbar ext install failed")

type Probe struct {
	config Config
	root   string
}

func NewProbe(
	config Config,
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
	home engine.Home,
) engine.Spec {
	return engine.Spec{
		Binary:   p.config.Binary,
		Home:     home,
		Version:  engine.V1,
		Timeouts: engine.DefaultTimeouts(),
	}
}

func (p Probe) activation(
	ctx context.Context,
) (
	cold Samples,
	slot Samples,
	err error,
) {
	home, err := engine.NewHome(filepath.Join(p.root, activationDir))
	if err != nil {
		return nil, nil, fmt.Errorf("activation: %w", err)
	}
	repo, err := engine.BuildRepo(ctx, p.root, engine.RepoSpec{Commits: 1})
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
	where target,
	err error,
) {
	open, err := openSession(ctx, spec)
	if err != nil {
		return target{}, fmt.Errorf("seed: %w", err)
	}
	where, err = createTarget(ctx, open, repo)
	return where, errors.Join(err, open.close(ctx))
}

func (p Probe) footerRun(
	ctx context.Context,
	spec engine.Spec,
	where target,
) (
	first time.Duration,
	rest Samples,
	err error,
) {
	open, err := openSession(ctx, spec)
	if err != nil {
		return 0, nil, fmt.Errorf("footer run: %w", err)
	}
	defer func() { err = errors.Join(err, open.close(ctx)) }()
	if first, err = open.timed(ctx, where.footerRequest()); err != nil {
		return 0, nil, fmt.Errorf("footer run: first call: %w", err)
	}
	for range footersPerRun {
		elapsed, callErr := open.timed(ctx, where.footerRequest())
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
	compile Samples,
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
	home, err := engine.NewHome(filepath.Join(p.root, fmt.Sprintf(installDirFmt, index)))
	if err != nil {
		return 0, fmt.Errorf("install: %w", err)
	}
	open, err := openSession(ctx, p.spec(home))
	if err != nil {
		return 0, fmt.Errorf("install: %w", err)
	}
	defer func() { err = errors.Join(err, open.close(ctx)) }()
	cli := client.CLI{Binary: p.config.Binary.Path, Dir: home.Root, Env: home.Env(nil)}
	start := time.Now()
	result, err := cli.Run(ctx, "", extCommand, installVerb, p.config.Package, jsonFlag)
	if err != nil {
		return 0, fmt.Errorf("install: %w", err)
	}
	if result.Exit != 0 {
		return 0, fmt.Errorf("install: exit %d: %s: %w", result.Exit, result.Stderr, ErrInstallFailed)
	}
	return time.Since(start), nil
}
