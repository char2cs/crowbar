package toolset

import "context"

type ProviderTools interface {
	ToolsOn(
		ctx context.Context,
		providerID string,
	) (
		bool,
		error,
	)
}
