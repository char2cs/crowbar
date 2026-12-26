package settlement

import "context"

type BootOpResumer interface {
	Resume(
		ctx context.Context,
	) error
}
