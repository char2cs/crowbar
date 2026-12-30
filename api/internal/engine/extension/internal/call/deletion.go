package call

import "context"

type Deletion interface {
	ForgetSpace(
		ctx context.Context,
		spaceID string,
	) error
}
