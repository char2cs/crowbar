package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type Descriptors interface {
	Reports(
		ctx context.Context,
	) (
		[]descriptor.Report,
		error,
	)
	Blocked(
		ctx context.Context,
	) (
		map[string]error,
		error,
	)
	Install(
		ctx context.Context,
		raw []byte,
	) (
		string,
		error,
	)
}
