package slot

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension/slot"
)

type Mode = slot.Mode

const (
	ModeNew    = slot.ModeNew
	ModeImport = slot.ModeImport
)

func parseMode(
	raw string,
) (
	mode Mode,
	err error,
) {
	switch Mode(raw) {
	case ModeNew, ModeImport:
		return Mode(raw), nil
	}
	return "", fmt.Errorf("%w: %q", ErrUnknownMode, raw)
}
