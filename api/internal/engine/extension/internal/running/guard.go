package running

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
)

type Guard interface {
	Standard(
		ctx context.Context,
		id extension.ID,
		invoke func(ctx context.Context) ([]any, error),
	) (
		results []any,
		err error,
	)
	Pulled(
		ctx context.Context,
		id extension.ID,
		invoke func(ctx context.Context) ([]any, error),
	) (
		results []any,
		err error,
	)
	Job(
		name string,
	) host.Runner
}
