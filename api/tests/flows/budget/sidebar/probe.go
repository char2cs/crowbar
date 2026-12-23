package sidebar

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
	active, activeErr := p.take(ctx, activeDir, activeWorktrees, asBuilt, watching(gitActive))
	subtitle, subtitleErr := p.take(ctx, subtitleDir, writes, asBuilt, watching(fileSubtitles))
	snapshot, snapshotErr := p.take(ctx, snapshotDir, writes, grow, snapshots)
	verdicts = []limit.Verdict{
		judged(limit.GitActive(), active, activeErr),
		judged(limit.FileSubtitle(), subtitle, subtitleErr),
		judged(limit.SidebarSnapshot(), snapshot, snapshotErr),
	}
	return verdicts, errors.Join(activeErr, subtitleErr, snapshotErr)
}

func judged(
	row limit.Row,
	verdict limit.Verdict,
	err error,
) limit.Verdict {
	if err != nil {
		return limit.Verdict{Row: row, Failure: fmt.Errorf("sidebar: %s: %w", row.Name, err)}
	}
	return verdict
}

func (p *probe) take(
	ctx context.Context,
	name string,
	count int,
	arrange func(context.Context, sidebar) error,
	measure func(context.Context, sidebar) (limit.Verdict, error),
) (
	verdict limit.Verdict,
	err error,
) {
	dir := filepath.Join(p.root, name)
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
	baseline, err := open.Resident(ctx)
	if err != nil {
		return verdict, err
	}
	trees, err := build(ctx, open, where, count)
	if err != nil {
		return verdict, errors.Join(err, gitTrouble(ctx, open))
	}
	held := sidebar{open: open, where: where, trees: trees, baseline: baseline}
	if err = arrange(ctx, held); err != nil {
		return verdict, err
	}
	return measure(ctx, held)
}

func asBuilt(
	context.Context,
	sidebar,
) error {
	return nil
}
