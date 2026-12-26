package connectref

import "context"

type Exec func(
	ctx context.Context,
	argv []string,
	env []string,
) ([]byte, error)
