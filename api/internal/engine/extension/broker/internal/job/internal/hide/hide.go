package hide

import "io"

func New(
	values []string,
	next io.Writer,
) (
	hidden io.WriteCloser,
) {
	return newHider(patternsOf(values), next)
}
