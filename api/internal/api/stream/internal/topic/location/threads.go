package location

import "context"

type Threads interface {
	Cwd(
		ctx context.Context,
		id string,
	) (
		string,
		error,
	)
}
