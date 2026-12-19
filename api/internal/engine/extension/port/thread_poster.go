package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type ThreadPoster interface {
	Post(
		ctx context.Context,
		id thread.ID,
		text string,
	) error
}
