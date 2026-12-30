package reading

import "context"

type Work interface {
	WorkingFolders(
		ctx context.Context,
		space string,
	) (
		[]string,
		error,
	)
}
