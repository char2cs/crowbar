package port

import (
	"context"
	"encoding/json"
)

type Tools interface {
	Owner(
		ctx context.Context,
		tool string,
	) (
		server string,
		err error,
	)
	Call(
		ctx context.Context,
		server string,
		tool string,
		arguments map[string]any,
	) (
		result json.RawMessage,
		err error,
	)
}
