package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
)

type ReadOperations interface {
	HiddenTargets(
		ctx context.Context,
	) (
		[]fact.Subject,
		error,
	)
}
