package harness

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

type Caller interface {
	Call(
		ctx context.Context,
		action string,
		args map[string]any,
	) (
		client.Response,
		error,
	)
}
