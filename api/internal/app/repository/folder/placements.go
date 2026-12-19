package folder

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Placements interface {
	Placement(
		ctx context.Context,
		space string,
		thread thread.ID,
	) (
		domainfolder.Placement,
		bool,
		error,
	)
	Placements(
		ctx context.Context,
		space string,
		ids []thread.ID,
	) (
		map[thread.ID]domainfolder.Placement,
		error,
	)
}
