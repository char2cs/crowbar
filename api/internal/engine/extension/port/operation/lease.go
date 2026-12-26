package operation

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Lease interface {
	Progress(
		ctx context.Context,
		id string,
		percent *uint8,
		text string,
	) error

	Hold(
		id string,
	) (
		release func(),
	)

	Lapse(
		ctx context.Context,
		id string,
		failure problem.Problem,
	) error

	SaveState(
		ctx context.Context,
		id string,
		state json.RawMessage,
	) error
}
