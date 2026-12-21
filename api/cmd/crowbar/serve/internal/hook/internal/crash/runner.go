//go:build testhooks

package crash

import "context"

type Runner interface {
	Bind(
		run func(ctx context.Context, id string) error,
	)
	Crash(
		ctx context.Context,
		id string,
	) error
}
