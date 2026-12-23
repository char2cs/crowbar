package shown

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
	"github.com/char2cs/crowbar/api/tests/flows/variant/boot"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
)

const appDir = "sh"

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
	launch desk.Launcher
}

func NewProbe(
	config limit.Config,
	root string,
	launch desk.Launcher,
) Probe {
	return &probe{config: config, root: root, launch: launch}
}

func (p *probe) Rows() []limit.Row {
	return []limit.Row{limit.ChatShown()}
}

func (p *probe) Measure(
	ctx context.Context,
) (
	verdicts []limit.Verdict,
	err error,
) {
	samples, err := p.drive(ctx)
	if err != nil {
		err = fmt.Errorf("chat shown: %w", err)
	}
	return []limit.Verdict{limit.Timed(limit.ChatShown(), samples, err)}, err
}

func (p *probe) drive(
	ctx context.Context,
) (
	samples limit.Samples,
	err error,
) {
	dir := filepath.Join(p.root, appDir)
	spec, _, err := session.NewSpec(ctx, p.config.Binary, p.config.Fakes, dir)
	if err != nil {
		return nil, err
	}
	repo, err := stage.BuildRepo(ctx, dir, stage.RepoSpec{Commits: 1})
	if err != nil {
		return nil, err
	}
	app := boot.NewAppBoot(p.launch)
	process, err := app.Start(ctx, spec)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, process.Stop(ctx)) }()
	if err = process.WaitHealthy(ctx); err != nil {
		return nil, err
	}
	address, err := engine.Develop(ctx, spec.Binary.Path, spec.Home, nil)
	if err != nil {
		return nil, err
	}
	open, err := session.Attach(address, process, spec.Home.Logs)
	if err != nil {
		return nil, err
	}
	where, err := session.CreateTarget(ctx, open, repo.Path)
	if err != nil {
		return nil, err
	}
	return journey{app: app.Shell()}.sends(ctx, where.Space)
}
