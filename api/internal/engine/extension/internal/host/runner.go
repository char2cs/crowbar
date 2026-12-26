package host

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Runner func(
	ctx context.Context,
	id extension.ID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
)
