package play

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
	"github.com/char2cs/crowbar/api/tests/flows/variant/treat"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

var ErrNeedsExtensions = errors.New("variant: the baseline engine has no extensions")

type Player struct {
	version     engine.APIVersion
	provisioner stage.Provisioner
}

func NewPlayer(
	version engine.APIVersion,
	provisioner stage.Provisioner,
) Player {
	return Player{version: version, provisioner: provisioner}
}

func (p Player) Execute(
	ctx context.Context,
	job verdict.Job,
) (
	err error,
) {
	if p.version == engine.V0 && needsExtensions(job.Case.Variant) {
		return fmt.Errorf("execute %s %s: %w: %w", job.Case.ID, job.Case.Name(), verdict.ErrSkipped, ErrNeedsExtensions)
	}
	session, err := p.provisioner.Open(ctx, job)
	if err != nil {
		return fmt.Errorf("execute %s %s: open: %w", job.Case.ID, job.Case.Name(), err)
	}
	defer func() { err = finish(ctx, session, err) }()
	return play(ctx, session, job, p.version)
}

func play(
	ctx context.Context,
	session stage.Session,
	job verdict.Job,
	version engine.APIVersion,
) error {
	declared := job.Scenario.ForVariant(job.Case.Variant, version)
	treatment := treat.TreatmentFor(session, job)
	if err := treatment.Prepare(ctx); err != nil {
		return fmt.Errorf("prepare %s: %w", job.Case.Variant, err)
	}
	whenErr := runWhen(ctx, session, StepsFor(declared.When, job.Case.Surface), treatment)
	refused := errors.Is(whenErr, refuse.ErrRefused)
	if refused {
		whenErr = nil
	}
	if err := treatment.Settle(ctx, whenErr); err != nil {
		return fmt.Errorf("settle %s: %w", job.Case.Variant, err)
	}
	if refused {
		return nil
	}
	return runThen(ctx, session, ChecksFor(declared.Then, job.Case.Surface))
}

func finish(
	ctx context.Context,
	session stage.Session,
	played error,
) error {
	if played == nil {
		return session.Close(ctx)
	}
	return errors.Join(played, session.Keep(), session.Close(ctx))
}

func needsExtensions(
	variant condition.Variant,
) bool {
	return slices.Contains([]condition.Variant{
		condition.VariantExtOff,
		condition.VariantExtOnAfterOff,
		condition.VariantExtCrash,
		condition.VariantExtReinstall,
	}, variant)
}
