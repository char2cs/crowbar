package variant

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
)

type attempt struct {
	link     Link
	request  binding.Request
	expect   map[string]any
	contains map[string]any
	ordered  map[string]any
}

func (a attempt) run(
	ctx context.Context,
) (
	response client.Response,
	err error,
) {
	if response, err = a.link.Do(ctx, a.request); err != nil {
		return client.Response{}, err
	}
	return response, errors.Join(
		expectResponse(response, a.expect),
		expectContains(response, a.contains),
		expectOrdered(response, a.ordered),
	)
}
