package mcpinject

import "context"

type renderer func(
	i *Injector,
	ctx context.Context,
	req Request,
	names []string,
) (
	Injection,
	error,
)
