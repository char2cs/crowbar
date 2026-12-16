package main

import "context"

type hookCrash interface {
	bind(
		run func(ctx context.Context, id string) error,
	)
	crash(
		ctx context.Context,
		id string,
	) error
}
