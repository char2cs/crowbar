package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
)

type ReadOperations interface {
	HiddenTargets(
		ctx context.Context,
	) (
		[]fact.Subject,
		error,
	)
}
