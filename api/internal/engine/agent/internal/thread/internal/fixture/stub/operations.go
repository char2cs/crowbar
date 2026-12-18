package stub

import (
	"context"
)

type Operations []string

func (o Operations) OpenCreates(
	context.Context,
) (
	[]string,
	error,
) {
	return o, nil
}
