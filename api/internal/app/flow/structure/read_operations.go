package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
)

type ReadOperations interface {
	HiddenTargets(
		ctx context.Context,
	) (
		[]fact.Subject,
		error,
	)
}
