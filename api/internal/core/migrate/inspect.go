package migrate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate/report"
	"github.com/char2cs/crowbar/api/internal/core/migrate/session"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"
)

func Inspect(
	ctx context.Context,
	h home.Home,
	cat *catalog.Catalog,
	implemented func(number int) bool,
	opts setting.Options,
) (
	report.Report,
	error,
) {
	return session.Inspect(ctx, h, cat, implemented, opts)
}
