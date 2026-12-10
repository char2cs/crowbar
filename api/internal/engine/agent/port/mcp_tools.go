package port

import "context"

type MCPTools interface {
	MCPEnabled(
		ctx context.Context,
		providerID string,
	) (
		bool,
		error,
	)
}
