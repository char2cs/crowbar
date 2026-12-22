package thread

import "context"

type Dirs interface {
	Cwd(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
}
