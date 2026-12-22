package settlement

import "context"

type BootOpDeletions interface {
	Deleted(
		ctx context.Context,
		id string,
	) (
		bool,
		error,
	)
}
