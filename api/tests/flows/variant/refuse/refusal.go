package refuse

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/request"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

const (
	refusalCode   = "unavailable"
	refusalStatus = http.StatusServiceUnavailable
	refusalSuffix = " is off"
	actionDot     = "."
)

var (
	ErrNotRefused = errors.New("variant: the owner's action was not refused while the owner is off")
	ErrRefused    = errors.New("variant: the owner refused and the flow ends")
)

type Refusal func(call invoke.Call) bool

func RefusesNothing(
	invoke.Call,
) bool {
	return false
}

func RefusedBy(
	extension string,
) Refusal {
	return func(call invoke.Call) bool {
		named := strings.HasPrefix(call.Action, extension+actionDot)
		addressed := call.Action == ActionExtensionAction && call.Args[extensionArg] == extension
		return named || addressed
	}
}

func CallOf(
	step script.Step,
) *invoke.Call {
	if step.Post != nil {
		return step.Post
	}
	return step.Get
}

func RefuseStep(
	ctx context.Context,
	session stage.Session,
	step script.Step,
) error {
	call := CallOf(step)
	to := request.Destination{Host: step.Host, As: step.As}
	before, err := ReadTree(ctx, session)
	if err != nil {
		return fmt.Errorf("refuse %q: tree before: %w", call.Action, err)
	}
	next, err := request.PrepareAs(ctx, session, to, *call)
	if err != nil {
		return fmt.Errorf("refuse %q: %w", call.Action, err)
	}
	response, err := next.Link.Do(ctx, next.Request)
	if err != nil {
		return fmt.Errorf("refuse %q: %w", call.Action, err)
	}
	if err = expectRefusal(response); err != nil {
		return fmt.Errorf("refuse %q: %w", call.Action, err)
	}
	if err = RequireSameTree(ctx, session, before); err != nil {
		return fmt.Errorf("refuse %q: tree after: %w", call.Action, err)
	}
	return ErrRefused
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
