package repair

import (
	"context"
)

type Applier interface {
	ApplyMove(
		ctx context.Context,
		id string,
		requestID string,
		note string,
	) error
}
