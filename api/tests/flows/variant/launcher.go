package variant

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

var ErrNoShell = errors.New("variant: no shell is available to drive")

type Launcher func(
	ctx context.Context,
	address string,
	home engine.Home,
) (
	shell Shell,
	stop func(ctx context.Context) error,
	err error,
)
