package submit

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
)

type Calls interface {
	CallIn(
		ctx context.Context,
		spaceID string,
	) (
		call scope.ContextCall,
		err error,
	)
}
