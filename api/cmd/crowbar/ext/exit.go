package ext

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/cmd/crowbar/ext/internal/transport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	exitUsage       = 2
	exitUnreachable = 19
)

var errUsage = errors.New("usage")

func ExitCode(
	err error,
) int {
	switch {
	case errors.Is(err, errUsage):
		return exitUsage
	case errors.Is(err, transport.ErrUnreachable):
		return exitUnreachable
	default:
		return registry.ExitOf(err.Error())
	}
}

func usage(
	err error,
) error {
	return fmt.Errorf("%w: %w", errUsage, err)
}
