package liverig

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func NoLauncher(
	context.Context,
	map[string]string,
	sandbox.Home,
) (
	desk.Shell,
	func(context.Context) error,
	error,
) {
	return desk.Shell{}, nil, errors.Join(verdict.ErrSkipped, desk.ErrNoShell)
}
