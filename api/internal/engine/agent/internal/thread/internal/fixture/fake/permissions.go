package fake

import (
	"context"
)

type Permissions struct {
	FallbackLevel string
	KnownLevels   []string
}

func (p Permissions) Default(
	context.Context,
) (
	string,
	error,
) {
	return p.FallbackLevel, nil
}

func (p Permissions) Levels(
	context.Context,
	string,
) (
	[]string,
	error,
) {
	return p.KnownLevels, nil
}
