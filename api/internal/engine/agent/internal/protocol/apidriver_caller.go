package protocol

import (
	"context"
	"encoding/json"
)

type apidriverCaller interface {
	Call(
		ctx context.Context,
		method string,
		params any,
	) (
		json.RawMessage,
		error,
	)
	Notify(
		method string,
		params any,
	) error
}
