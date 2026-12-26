package repair

import (
	"context"
)

type Moves interface {
	Repair(
		ctx context.Context,
		threadID string,
	) error
}
