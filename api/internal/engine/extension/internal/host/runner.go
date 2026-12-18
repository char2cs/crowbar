package host

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Runner func(
	ctx context.Context,
	id domain.ExtensionID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
)
