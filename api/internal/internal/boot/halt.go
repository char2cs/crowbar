package boot

import (
	"errors"
	"log/slog"
	"slices"

	migratehalt "github.com/char2cs/crowbar/api/internal/core/migrate/halt"
)

func WarnHalted(
	err error,
) {
	if besidesHalt(err) {
		slog.Warn("internal: boot halted, and more failed", "err", err)
	}
}

func besidesHalt(
	err error,
) bool {
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		return slices.ContainsFunc(joined.Unwrap(), besidesHalt)
	}
	if next := errors.Unwrap(err); next != nil {
		return besidesHalt(next)
	}
	var halt *migratehalt.Halt
	return !errors.As(err, &halt)
}
