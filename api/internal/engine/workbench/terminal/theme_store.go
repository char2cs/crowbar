package terminal

import "context"

type ThemeStore interface {
	Get(
		ctx context.Context,
	) (
		StoreTheme,
		bool,
		error,
	)
	Set(
		ctx context.Context,
		theme StoreTheme,
	) error
}
