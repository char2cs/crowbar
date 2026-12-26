package process

import "context"

type Launcher interface {
	Launch(
		ctx context.Context,
		argv []string,
		env []string,
		dir string,
	) (
		Handle,
		error,
	)
}
