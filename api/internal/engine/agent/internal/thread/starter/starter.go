package starter

import (
	"context"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Starter interface {
	Start(
		ctx context.Context,
		id string,
	) (
		modelrecord.Record,
		error,
	)
}
