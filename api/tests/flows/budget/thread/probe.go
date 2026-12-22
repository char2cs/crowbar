package thread

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
)

const (
	threadDir = "t"
	actions   = 20
)

type Probe interface {
	Rows() []limit.Row
	Measure(
		ctx context.Context,
	) (
		[]limit.Verdict,
		error,
	)
}

type probe struct {
	config limit.Config
	root   string
}

type scene struct {
	open     session.Session
	where    session.Target
	provider session.Provider
}

func NewProbe(
	config limit.Config,
	root string,
) Probe {
	return &probe{config: config, root: root}
}

func (p *probe) Rows() []limit.Row {
	return []limit.Row{limit.ChatShown(), limit.RunnerSpawned(), limit.PromptOverhead()}
}

func (p *probe) Measure(
	ctx context.Context,
) (
	verdicts []limit.Verdict,
	err error,
) {
	dir := filepath.Join(p.root, threadDir)
	spec, provider, err := session.NewSpec(ctx, p.config.Binary, p.config.Fakes, dir)
	if err != nil {
		return nil, fmt.Errorf("thread: %w", err)
	}
	repo, err := stage.BuildRepo(ctx, dir, stage.RepoSpec{Commits: 1})
	if err != nil {
		return nil, fmt.Errorf("thread: %w", err)
	}
	open, err := session.OpenSession(ctx, spec)
	if err != nil {
		return nil, fmt.Errorf("thread: %w", err)
	}
	defer func() { err = errors.Join(err, open.Close(ctx)) }()
	where, err := session.CreateTarget(ctx, open, repo.Path)
	if err != nil {
		return nil, fmt.Errorf("thread: %w", err)
	}
	return measure(ctx, scene{open: open, where: where, provider: provider})
}

func measure(
	ctx context.Context,
	at scene,
) (
	verdicts []limit.Verdict,
	err error,
) {
	prompts, promptErr := at.prompts(ctx)
	spawns, spawnErr := at.spawns(ctx)
	shown, shownErr := at.shown(ctx)
	verdicts = []limit.Verdict{
		limit.Timed(limit.ChatShown(), shown),
		limit.Timed(limit.RunnerSpawned(), spawns),
		limit.Timed(limit.PromptOverhead(), prompts),
	}
	return verdicts, errors.Join(shownErr, spawnErr, promptErr)
}
