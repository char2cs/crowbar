package fault

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
)

const armPath = "/testhooks/fault"

var ErrNotArmed = errors.New("fault: engine refused the engine-error fault")

type EngineError struct {
	locate func() (string, error)
}

func NewEngineError(
	locate func() (string, error),
) EngineError {
	return EngineError{locate: locate}
}

func (e EngineError) Arm(
	ctx context.Context,
	fault condition.Fault,
) (
	err error,
) {
	address, err := e.locate()
	if err != nil {
		return fmt.Errorf("arm engine-error %q: %w", fault.Op, err)
	}
	endpoint, err := client.NewEndpoint(address)
	if err != nil {
		return fmt.Errorf("arm engine-error %q: %w", fault.Op, err)
	}
	body, err := json.Marshal(armRequest{Op: fault.Op, Status: fault.Status, Times: fault.Times})
	if err != nil {
		return fmt.Errorf("arm engine-error %q: %w", fault.Op, err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.URL(armPath), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("arm engine-error %q: %w", fault.Op, err)
	}
	response, err := endpoint.HTTPClient().Do(request)
	if err != nil {
		return fmt.Errorf("arm engine-error %q: %w", fault.Op, err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("arm engine-error %q: status %d: %w", fault.Op, response.StatusCode, ErrNotArmed)
	}
	return nil
}
