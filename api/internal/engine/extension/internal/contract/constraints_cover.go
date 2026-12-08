package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type ConstraintsCover interface {
	Covers(
		ctx context.Context,
		owner domain.ExtensionID,
		spaceID string,
		path string,
	) (
		covered bool,
		err error,
	)
}
