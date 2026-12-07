package port

import "context"

type Terminal interface {
	CreateCommand(
		ctx context.Context,
		spaceID string,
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
