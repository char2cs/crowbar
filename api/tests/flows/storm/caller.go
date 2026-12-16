package storm

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
)

type Caller interface {
	Do(ctx context.Context, request binding.Request) (client.Response, error)
}
