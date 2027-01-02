package editing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Editor interface {
	Rename(
		ctx context.Context,
		id string,
		name string,
	) (
		space.Space,
		error,
	)
	Reorder(
		ctx context.Context,
		id string,
		order int,
	) (
		space.Space,
		error,
	)
	SetTheme(
		ctx context.Context,
		id string,
		theme string,
	) (
		space.Space,
		error,
	)
	OfferTheme(
		ctx context.Context,
		id string,
		theme string,
	) (
		space.Space,
		error,
	)
}
