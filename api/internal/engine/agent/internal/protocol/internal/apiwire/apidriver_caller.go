package apiwire

import (
	"context"
	"encoding/json"
)

type ApidriverCaller interface {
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
