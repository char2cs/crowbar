package variant

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

var ErrNeedsExtensions = errors.New("variant: the baseline engine has no extensions")

type Player struct {
	version     daemon.APIVersion
	provisioner Provisioner
}

func NewPlayer(
	version daemon.APIVersion,
	provisioner Provisioner,
) Player {
	return Player{version: version, provisioner: provisioner}
}

func (p Player) Execute(
	ctx context.Context,
	job Job,
) (
	err error,
) {
	if p.version == daemon.V0 && needsExtensions(job.Case.Variant) {
		return fmt.Errorf("execute %s %s: %w: %w", job.Case.ID, job.Case.Name(), ErrSkipped, ErrNeedsExtensions)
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
	session Session,
	job Job,
	version daemon.APIVersion,
) error {
	declared := job.Scenario.ForVariant(job.Case.Variant, version)
	treatment := treatmentFor(session, job)
	if err := treatment.Prepare(ctx); err != nil {
		return fmt.Errorf("prepare %s: %w", job.Case.Variant, err)
	}
	whenErr := runWhen(ctx, session, stepsFor(declared.When, job.Case.Surface), treatment)
	refused := errors.Is(whenErr, errRefused)
	if refused {
		whenErr = nil
	}
	if err := treatment.Settle(ctx, whenErr); err != nil {
		return fmt.Errorf("settle %s: %w", job.Case.Variant, err)
	}
	if refused {
		return nil
	}
	return runThen(ctx, session, checksFor(declared.Then, job.Case.Surface))
}

func finish(
	ctx context.Context,
	session Session,
	played error,
) error {
	if played == nil {
		return session.Close(ctx)
	}
	return errors.Join(played, session.Keep(), session.Close(ctx))
}

func needsExtensions(
	variant scenario.Variant,
) bool {
	return slices.Contains([]scenario.Variant{
		scenario.VariantExtOff,
		scenario.VariantExtOnAfterOff,
		scenario.VariantExtCrash,
		scenario.VariantExtReinstall,
	}, variant)
}
