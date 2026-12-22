package server

import (
	"context"
)

type Accessor interface {
	Commander
	Lifecycle
}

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
) Accessor {
	return accessor{engine: engine, cwd: cwd}
}
