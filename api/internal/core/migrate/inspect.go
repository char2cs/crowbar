package migrate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate/report"
	"github.com/char2cs/crowbar/api/internal/core/migrate/session"
)

func Inspect(
	ctx context.Context,
	h home.Home,
	cat *catalog.Catalog,
	implemented func(number int) bool,
	opts apply.Options,
) (
	report.Report,
	error,
) {
	return session.Inspect(ctx, h, cat, implemented, opts)
}
