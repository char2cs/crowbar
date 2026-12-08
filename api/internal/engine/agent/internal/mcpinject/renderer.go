package mcpinject

import "context"

type renderer func(
	ctx context.Context,
	req Request,
	names []string,
) (
	Injection,
	error,
)
