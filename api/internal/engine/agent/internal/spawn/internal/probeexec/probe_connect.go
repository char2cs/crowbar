package probeexec

import "context"

type ProbeConnect func(
	ctx context.Context,
	argv []string,
	env []string,
) (
	[]byte,
	error,
)
