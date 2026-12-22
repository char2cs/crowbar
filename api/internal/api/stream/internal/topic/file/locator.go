package file

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/location"
)

type Locator interface {
	Locate(
		ctx context.Context,
		id string,
	) (
		at location.Location,
		err error,
	)
}
