package connectref

import "context"

type ConnectExec func(
	ctx context.Context,
	argv []string,
	env []string,
) ([]byte, error)
