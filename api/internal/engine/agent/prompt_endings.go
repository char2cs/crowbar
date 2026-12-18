package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type promptEndings struct {
	ender *lifecycle.ProcessEnder
}

func (p promptEndings) MarkEnding(
	runner session.Runner,
	cause string,
) (
	retiring bool,
) {
	_, retiring = p.ender.MarkEnding(runner, cause)
	return retiring
}

func (p promptEndings) EndMarked(
	ctx context.Context,
	runner session.Runner,
) error {
	return p.ender.EndMarked(ctx, runner)
}
