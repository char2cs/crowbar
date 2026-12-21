package migrate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate/session"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"
)

func Begin(
	ctx context.Context,
	h home.Home,
	cat *catalog.Catalog,
	opts setting.Options,
) (
	*session.Session,
	error,
) {
	return session.Begin(ctx, h, cat, opts)
}
