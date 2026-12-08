package thread

import "context"

type CreateFooters interface {
	Declares(
		ctx context.Context,
		folderID string,
	) (
		bool,
		error,
	)
}
