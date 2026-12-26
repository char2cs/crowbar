package host

import (
	"context"
	"encoding/json"
)

type messenger interface {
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
