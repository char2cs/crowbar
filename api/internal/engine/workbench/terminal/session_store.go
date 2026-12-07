package terminal

import "context"

type SessionStore interface {
	Save(
		ctx context.Context,
		session StoreSession,
	) error
	Delete(
		ctx context.Context,
		id string,
	) error
	List(
		ctx context.Context,
	) (
		[]StoreSession,
		error,
	)
}
