package folder

import "fmt"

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
		return "", invalid("font", fmt.Sprintf("font %q is not heading, mono or text", raw))
	}
}
