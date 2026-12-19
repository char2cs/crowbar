package birth

import (
	"context"

	profilerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/profile"
)

type Profiles interface {
	Get(
		ctx context.Context,
		id string,
	) (
		profilerow.Row,
		bool,
		error,
	)
}
