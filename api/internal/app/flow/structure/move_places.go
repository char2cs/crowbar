package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type MovePlaces interface {
	Place(
		ctx context.Context,
		space string,
		thread domain.ThreadID,
		at domainfolder.Placement,
		working domainfolder.Working,
	) error
}
