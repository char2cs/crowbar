package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Poster interface {
	Post(
		ctx context.Context,
		id thread.ID,
		text string,
	) error
}
