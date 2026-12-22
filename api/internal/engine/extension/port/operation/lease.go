package operation

import (
	"context"
	"encoding/json"
)

type Lease interface {
	Renew(
		ctx context.Context,
		id string,
	) error

	Hold(
		id string,
	) (
		release func(),
	)

	Lapse(
		ctx context.Context,
		id string,
		reason string,
	) error

	SaveState(
		ctx context.Context,
		id string,
		state json.RawMessage,
	) error
}
