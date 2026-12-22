package desk

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
)

var ErrNoShell = errors.New("variant: no shell is available to drive")

type Launcher func(
	ctx context.Context,
	env map[string]string,
	home sandbox.Home,
) (
	shell Shell,
	stop func(ctx context.Context) error,
	err error,
)
