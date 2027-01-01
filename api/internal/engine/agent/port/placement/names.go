package placement

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Names interface {
	PlaceName(
		ctx context.Context,
		thread thread.ID,
		folderID string,
	) (
		string,
		error,
	)
}
