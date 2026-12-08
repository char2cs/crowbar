package variant

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type Cleanups = cleanups

func Place(
	ctx context.Context,
	fixtures string,
	workdir string,
	declared []scenario.Fixture,
) (
	Placement,
	error,
) {
	return place(ctx, fixtures, workdir, declared)
}

func CaptureInto(
	scope *Scope,
	pointers map[string]string,
	document []byte,
) error {
	return capture(scope, pointers, document)
}

func (s Session) Target(
	name string,
) (
	Host,
	error,
) {
	return s.target(name)
}

func StepsFor(
	steps []scenario.Step,
	surface scenario.Surface,
) []scenario.Step {
	return stepsFor(steps, surface)
}

func ChecksFor(
	checks []scenario.Check,
	surface scenario.Surface,
) []scenario.Check {
	return checksFor(checks, surface)
}
