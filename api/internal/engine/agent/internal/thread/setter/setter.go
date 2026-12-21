package setter

import (
	"context"
)

type Setter interface {
	SetPermissionLevel(
		ctx context.Context,
		id string,
		level string,
	) error
	SetSelection(
		ctx context.Context,
		id string,
		modelID string,
		effort string,
	) error
	SetSurface(
		ctx context.Context,
		id string,
		surface string,
	) error
}
