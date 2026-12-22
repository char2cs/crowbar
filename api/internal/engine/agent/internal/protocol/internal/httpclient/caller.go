package httpclient

import (
	"context"
	"encoding/json"
)

type Caller interface {
	Call(
		ctx context.Context,
		name string,
		params json.RawMessage,
	) (
		json.RawMessage,
		error,
	)
	Reply(
		ctx context.Context,
		request string,
		id string,
		result json.RawMessage,
	) error
}
