package toolswitch

import "context"

type Switch interface {
	MCPEnabled(
		ctx context.Context,
		id string,
	) (
		bool,
		error,
	)
}
