package deadletter

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

type Store interface {
	Put(
		ctx context.Context,
		letter port.Letter,
	) error
	List(
		ctx context.Context,
		subscriber string,
	) (
		letters []port.Letter,
		err error,
	)
	Delete(
		ctx context.Context,
		subscriber string,
		source string,
		seq int64,
	) error
}
