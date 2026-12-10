package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type BootPlaceRows interface {
	Place(
		ctx context.Context,
		space string,
		thread domain.ThreadID,
		at domainfolder.Placement,
		working domainfolder.Working,
	) error
	Drop(
		ctx context.Context,
		space string,
		thread domain.ThreadID,
		working domainfolder.Working,
	) error
	RowsWithoutThread(
		ctx context.Context,
		space string,
		known []domain.ThreadID,
	) (
		[]domain.ThreadID,
		error,
	)
}
