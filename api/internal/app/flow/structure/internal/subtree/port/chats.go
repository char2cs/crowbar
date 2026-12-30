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
	PersonWrote(
		ctx context.Context,
		id string,
	) (
		bool,
		error,
	)
}
