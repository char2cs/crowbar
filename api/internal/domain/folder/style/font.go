package style

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder/refusal"
)

type Font string

const (
	FontHeading Font = "heading"
	FontMono    Font = "mono"
	FontText    Font = "text"
)

func ParseFont(
	raw string,
) (
	font Font,
	err error,
) {
	switch parsed := Font(raw); parsed {
	case FontHeading, FontMono, FontText:
		return parsed, nil
	default:
		return "", refusal.Invalid("font", fmt.Sprintf("font %q is not heading, mono or text", raw))
	}
}
