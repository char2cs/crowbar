package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type DeadLetters interface {
	Put(
		ctx context.Context,
		letter event.Letter,
	) error
	List(
		ctx context.Context,
		subscriber string,
	) (
		letters []event.Letter,
		err error,
	)
	Delete(
		ctx context.Context,
		subscriber string,
		source string,
		seq int64,
	) error
}
