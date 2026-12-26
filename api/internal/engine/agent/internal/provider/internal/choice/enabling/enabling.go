package enabling

import "context"

type Enabling interface {
	RequireEnabled(
		ctx context.Context,
		id string,
	) error
	MCPEnabled(
		ctx context.Context,
		id string,
	) (
		bool,
		error,
	)
}
