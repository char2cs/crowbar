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

	SaveState(
		ctx context.Context,
		id string,
		state json.RawMessage,
	) error
}
