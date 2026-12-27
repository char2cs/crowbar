package terminal

import (
	"context"
)

type Host interface {
	CreateCommand(
		ctx context.Context,
		owner Owner,
		cwd string,
		argv []string,
		env []string,
		onExit func(code int, screen string),
	) (
		string,
		error,
	)
	TerminateGraceful(
		ctx context.Context,
		sessionID string,
	) error
	Write(
		ctx context.Context,
		sessionID string,
		data []byte,
	) error
}
