package newthread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
)

type SubmitIntents interface {
	Store(
		ctx context.Context,
		id string,
		intent fact.Intent,
	) error
}
