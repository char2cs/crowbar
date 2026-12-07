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
