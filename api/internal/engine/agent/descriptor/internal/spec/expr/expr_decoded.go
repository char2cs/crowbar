package expr

import (
	"strings"
)

func Decoded(
	path string,
	inner string,
) Alternative {
	return Alternative{path: strings.TrimSpace(path), inner: strings.TrimSpace(inner)}
}
