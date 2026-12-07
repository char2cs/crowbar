package deadletter

import "context"

type Store interface {
	Put(
		ctx context.Context,
		letter Letter,
	) error
	List(
		ctx context.Context,
		subscriber string,
	) (
		letters []Letter,
		err error,
	)
	Delete(
		ctx context.Context,
		subscriber string,
		source string,
		seq int64,
	) error
}
