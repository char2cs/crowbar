package slot

import "fmt"

type Mode string

const (
	ModeNew    Mode = "new"
	ModeImport Mode = "import"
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
