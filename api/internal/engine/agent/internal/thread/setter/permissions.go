package setter

import (
	"context"
)

type Permissions interface {
	Levels(
		ctx context.Context,
		providerID string,
	) (
		[]string,
		error,
	)
}
