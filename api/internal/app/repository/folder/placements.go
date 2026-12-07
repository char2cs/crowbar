package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Placements interface {
	Placement(
		ctx context.Context,
		space string,
		thread domain.ThreadID,
	) (
		domainfolder.Placement,
		bool,
		error,
	)
	Placements(
		ctx context.Context,
		space string,
		ids []domain.ThreadID,
	) (
		map[domain.ThreadID]domainfolder.Placement,
		error,
	)
}
