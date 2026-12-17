package manager

import (
	"context"
	"encoding/json"
)

type Messenger interface {
	Request(
		ctx context.Context,
		method string,
		params any,
	) (json.RawMessage, error)
	Notify(
		ctx context.Context,
		method string,
		params any,
	) error
}
