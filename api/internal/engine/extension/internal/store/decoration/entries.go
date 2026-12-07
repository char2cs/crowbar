package decoration

import "context"

type Entries interface {
	Find(
		ctx context.Context,
		key Key,
	) (
		*Entry,
		error,
	)
	Put(
		ctx context.Context,
		entry Entry,
	) error
	Delete(
		ctx context.Context,
		key Key,
	) error
}
