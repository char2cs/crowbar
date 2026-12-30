package announce

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Holder interface {
	Spaces(
		ctx context.Context,
		id extension.ID,
	) (
		spaces []string,
		err error,
	)
}
