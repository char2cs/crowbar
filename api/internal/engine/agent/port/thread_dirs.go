package port

import "context"

type ThreadDirs interface {
	Cwd(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
}
