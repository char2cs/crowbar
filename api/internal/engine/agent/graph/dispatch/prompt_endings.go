package dispatch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
)

type promptEndings struct {
	ender process.Ending
}

func (p promptEndings) MarkEnding(
	runner model.Runner,
	cause string,
) (
	retiring bool,
) {
	_, retiring = p.ender.MarkEnding(runner, cause)
	return retiring
}

func (p promptEndings) EndMarked(
	ctx context.Context,
	runner model.Runner,
) error {
	return p.ender.EndMarked(ctx, runner)
}
