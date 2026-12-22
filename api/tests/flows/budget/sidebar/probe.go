package sidebar

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
)

const (
	activeDir   = "sa"
	subtitleDir = "sf"
	snapshotDir = "ss"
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

type sidebar struct {
	open  session.Session
	where session.Target
	trees []worktree
}

type measurement struct {
	row       limit.Row
	dir       string
	worktrees int
	measure   func(context.Context, sidebar) (limit.Verdict, error)
}

func NewProbe(
	config limit.Config,
	root string,
) Probe {
	return &probe{config: config, root: root}
}

func (p *probe) Rows() []limit.Row {
	return []limit.Row{limit.GitActive(), limit.FileSubtitle(), limit.SidebarSnapshot()}
}

func (p *probe) Measure(
	ctx context.Context,
) (
	verdicts []limit.Verdict,
	err error,
) {
	measurements := []measurement{
		{row: limit.GitActive(), dir: activeDir, worktrees: activeWorktrees, measure: gitActive},
		{row: limit.FileSubtitle(), dir: subtitleDir, worktrees: writes, measure: fileSubtitles},
		{row: limit.SidebarSnapshot(), dir: snapshotDir, worktrees: writes, measure: snapshots},
	}
	var failures []error
	for _, taken := range measurements {
		verdict, takeErr := p.take(ctx, taken)
		if takeErr != nil {
			takeErr = fmt.Errorf("sidebar: %s: %w", taken.row.Name, takeErr)
			verdict = limit.Verdict{Row: taken.row, Failure: takeErr}
		}
		verdicts, failures = append(verdicts, verdict), append(failures, takeErr)
	}
	return verdicts, errors.Join(failures...)
}

func (p *probe) take(
	ctx context.Context,
	taken measurement,
) (
	verdict limit.Verdict,
	err error,
) {
	dir := filepath.Join(p.root, taken.dir)
	spec, _, err := session.NewSpec(ctx, p.config.Binary, p.config.Fakes, dir)
	if err != nil {
		return verdict, err
	}
	repo, err := stage.BuildRepo(ctx, dir, stage.RepoSpec{Commits: 1})
	if err != nil {
		return verdict, err
	}
	open, err := session.OpenSession(ctx, spec)
	if err != nil {
		return verdict, err
	}
	defer func() { err = errors.Join(err, open.Close(ctx)) }()
	where, err := session.CreateTarget(ctx, open, repo.Path)
	if err != nil {
		return verdict, err
	}
	trees, err := build(ctx, open, where, taken.worktrees)
	if err != nil {
		return verdict, errors.Join(err, gitTrouble(ctx, open))
	}
	return watched(ctx, sidebar{open: open, where: where, trees: trees}, taken.measure)
}

func watched(
	ctx context.Context,
	held sidebar,
	measure func(context.Context, sidebar) (limit.Verdict, error),
) (
	verdict limit.Verdict,
	err error,
) {
	stream, err := held.open.Watch(ctx, held.where.Space)
	if err != nil {
		return verdict, err
	}
	drained := drain(ctx, stream)
	defer func() {
		err = errors.Join(err, stream.Close())
		<-drained
	}()
	return measure(ctx, held)
}

func drain(
	ctx context.Context,
	stream *client.Stream,
) (
	drained chan struct{},
) {
	drained = make(chan struct{})
	go func() {
		defer close(drained)
		readAll(ctx, stream)
	}()
	return drained
}

func readAll(
	ctx context.Context,
	stream *client.Stream,
) {
	for {
		if _, err := stream.Read(ctx, deadline(ctx)); err != nil {
			return
		}
	}
}
