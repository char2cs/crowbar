package server

import (
	"context"
)

type accessor struct {
	engine Engine
	cwd    func(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
}

func New(
	engine Engine,
	cwd func(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	),
) (
	commander Commander,
	lifecycle Lifecycle,
) {
	built := accessor{engine: engine, cwd: cwd}
	return built, built
}
