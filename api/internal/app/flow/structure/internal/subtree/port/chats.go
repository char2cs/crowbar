package port

import "context"

type Chats interface {
	Working(
		ctx context.Context,
		id string,
	) (
		bool,
		error,
	)
	Keep(
		ctx context.Context,
		id string,
		dir string,
	) error
	PersonWrote(
		ctx context.Context,
		id string,
	) (
		bool,
		error,
	)
}
