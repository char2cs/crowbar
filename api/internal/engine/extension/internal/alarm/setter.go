package alarm

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Setter interface {
	Set(
		ctx context.Context,
		owner extension.ID,
		key string,
		spaceID string,
		when Moment,
	) error
	Clear(
		ctx context.Context,
		owner extension.ID,
		key string,
	) error
	LocalNow() string
}
