package manifestfetch

import "context"

type Toggle interface {
	Enabled(ctx context.Context) (
		enabled bool,
		err error,
	)
	Enable(ctx context.Context) error
	Disable(ctx context.Context) error
}
