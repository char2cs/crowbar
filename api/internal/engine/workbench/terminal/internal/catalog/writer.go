package catalog

import (
	"context"

	profilerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/profile"
)

type Writer interface {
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
