package variant

import (
	"context"
	"errors"
	"fmt"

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

func Unavailable(
	_ context.Context,
	_ string,
	_ engine.Home,
) (
	shell Shell,
	stop func(ctx context.Context) error,
	err error,
) {
	return Shell{}, nil, fmt.Errorf("launch shell: %w: %w", ErrSkipped, ErrNoShell)
}
