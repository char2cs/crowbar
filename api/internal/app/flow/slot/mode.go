package slot

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Mode = domain.SlotMode

const (
	ModeNew    = domain.SlotModeNew
	ModeImport = domain.SlotModeImport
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
