package fake

import (
	"context"
)

const RootDir = "/space"

type Roots struct{}

func (Roots) Root(
	context.Context,
	string,
) (
	string,
	error,
) {
	return RootDir, nil
}
