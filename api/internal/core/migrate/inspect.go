package migrate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/session"
)

func Inspect(
	ctx context.Context,
	h home.Home,
	cat *Catalog,
	implemented func(number int) bool,
	opts Options,
) (
	Report,
	error,
) {
	return session.Inspect(ctx, h, cat, implemented, opts)
}
