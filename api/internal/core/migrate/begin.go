package migrate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/session"
)

func Begin(
	ctx context.Context,
	h home.Home,
	cat *Catalog,
	opts Options,
) (
	*Session,
	error,
) {
	return session.Begin(ctx, h, cat, opts)
}
