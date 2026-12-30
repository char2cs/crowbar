package rowwork

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/work"
)

type Source interface {
	WorkingFolders(
		ctx context.Context,
		space string,
	) (
		map[string]bool,
		error,
	)
	Changed() <-chan work.Row
}
