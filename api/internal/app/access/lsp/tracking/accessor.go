package tracking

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
	opener Opener,
	observer Observer,
) {
	built := accessor{engine: engine, cwd: cwd}
	return built, built
}
