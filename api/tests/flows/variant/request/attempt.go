package request

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
)

const bodyLimit = 2000

type attempt struct {
	Link     endpoint.Link
	Request  binding.Request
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
	if response, err = a.Link.Do(ctx, a.Request); err != nil {
		return client.Response{}, err
	}
	failed := errors.Join(
		ledger.ExpectResponse(response, a.expect),
		ledger.ExpectContains(response, a.contains),
		ledger.ExpectOrdered(response, a.ordered),
	)
	if failed == nil {
		return response, nil
	}
	return response, fmt.Errorf("%w: response body %s", failed, response.Body[:min(len(response.Body), bodyLimit)])
}
