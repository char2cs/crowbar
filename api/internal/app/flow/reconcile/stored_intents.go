package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
)

type StoredIntents interface {
	Store(
		ctx context.Context,
		id string,
		intent fact.Intent,
	) error
}
