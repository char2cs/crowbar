package reading

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
)

type Operations interface {
	HiddenTargets(
		ctx context.Context,
	) (
		[]fact.Subject,
		error,
	)
}
