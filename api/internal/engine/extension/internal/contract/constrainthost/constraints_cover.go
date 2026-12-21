package constrainthost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type ConstraintsCover interface {
	Covers(
		ctx context.Context,
		owner extension.ID,
		spaceID string,
		path string,
	) (
		covered bool,
		err error,
	)
}
