package catalog

import (
	"context"

	profilerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/profile"
)

type ProfileStore interface {
	List(
		ctx context.Context,
	) (
		[]profilerow.Row,
		error,
	)
	Get(
		ctx context.Context,
		id string,
	) (
		profilerow.Row,
		bool,
		error,
	)
	Create(
		ctx context.Context,
		profile profilerow.Row,
	) (
		profilerow.Row,
		error,
	)
	Update(
		ctx context.Context,
		profile profilerow.Row,
	) (
		profilerow.Row,
		error,
	)
	Delete(
		ctx context.Context,
		id string,
	) error
}
