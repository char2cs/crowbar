package activation

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
)

const (
	restarts      = 20
	footersPerRun = 5
	footerDir     = "f"
)

func (p *probe) footer(
	ctx context.Context,
) (
	cold limit.Samples,
	slot limit.Samples,
	err error,
) {
	dir := filepath.Join(p.root, footerDir)
	spec, _, err := session.NewSpec(ctx, p.config.Binary, p.config.Fakes, dir)
	if err != nil {
		return nil, nil, fmt.Errorf("footer: %w", err)
	}
	repo, err := stage.BuildRepo(ctx, dir, stage.RepoSpec{Commits: 1})
	if err != nil {
		return nil, nil, fmt.Errorf("footer: %w", err)
	}
	where, err := seed(ctx, spec, repo.Path)
	if err != nil {
		return nil, nil, fmt.Errorf("footer: %w", err)
	}
	for range restarts {
		first, rest, runErr := footerRun(ctx, spec, where)
		if runErr != nil {
			return cold, slot, runErr
		}
		cold = append(cold, first)
		slot = append(slot, rest...)
	}
	return cold, slot, nil
}

func seed(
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

func footerRun(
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
