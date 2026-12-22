package assistance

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
	assistant Assistant,
	actions Actions,
) {
	built := accessor{engine: engine, cwd: cwd}
	return built, built
}
