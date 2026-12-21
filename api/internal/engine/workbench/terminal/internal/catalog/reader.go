package catalog

import (
	"context"

	profilerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/profile"
)

type reader interface {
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
}
