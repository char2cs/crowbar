package variant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const (
	refusalCode   = "unavailable"
	refusalStatus = http.StatusServiceUnavailable
	refusalSuffix = " is off"
	actionDot     = "."
)

var (
	ErrNotRefused = errors.New("variant: the owner's action was not refused while the owner is off")
	errRefused    = errors.New("variant: the owner refused and the flow ends")
)

type Refusal func(call scenario.Call) bool

func refusesNothing(
	scenario.Call,
) bool {
	return false
}

func refusedBy(
	extension string,
) Refusal {
	return func(call scenario.Call) bool {
		named := strings.HasPrefix(call.Action, extension+actionDot)
		addressed := call.Action == ActionExtensionAction && call.Args[extensionArg] == extension
		return named || addressed
	}
}

func callOf(
	step scenario.Step,
) *scenario.Call {
	if step.Post != nil {
		return step.Post
	}
	return step.Get
}

func refuseStep(
	ctx context.Context,
	session Session,
	step scenario.Step,
) error {
	call := callOf(step)
	to := destination{host: step.Host, as: step.As}
	before, err := readTree(ctx, session)
	if err != nil {
		return fmt.Errorf("refuse %q: tree before: %w", call.Action, err)
	}
	next, err := prepareAs(ctx, session, to, *call)
	if err != nil {
		return fmt.Errorf("refuse %q: %w", call.Action, err)
	}
	response, err := next.link.Do(ctx, next.request)
	if err != nil {
		return fmt.Errorf("refuse %q: %w", call.Action, err)
	}
	if err = expectRefusal(response); err != nil {
		return fmt.Errorf("refuse %q: %w", call.Action, err)
	}
	if err = requireSameTree(ctx, session, before); err != nil {
		return fmt.Errorf("refuse %q: tree after: %w", call.Action, err)
	}
	return errRefused
}

func expectRefusal(
	response client.Response,
) error {
	var failure struct {
		Code  string `json:"code"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(response.Body, &failure); err != nil {
		return fmt.Errorf("decode refusal: %w", err)
	}
	refused := response.Status == refusalStatus && failure.Code == refusalCode && strings.HasSuffix(failure.Error, refusalSuffix)
	if !refused {
		return fmt.Errorf("status %d code %q error %q: %w", response.Status, failure.Code, failure.Error, ErrNotRefused)
	}
	return nil
}
