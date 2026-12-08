package mcpinject

import "context"

type ToolSwitch interface {
	MCPEnabled(
		ctx context.Context,
		providerID string,
	) (
		bool,
		error,
	)
}
