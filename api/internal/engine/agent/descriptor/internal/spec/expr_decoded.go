package spec

import "strings"

func Decoded(
	path string,
	inner string,
) ExprAlternative {
	return ExprAlternative{path: strings.TrimSpace(path), inner: strings.TrimSpace(inner)}
}
