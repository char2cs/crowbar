package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Poster interface {
	Post(
		ctx context.Context,
		id domain.ThreadID,
		text string,
	) error
}
