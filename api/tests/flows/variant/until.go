package variant

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func callAPIUntil(
	ctx context.Context,
	session Session,
	to destination,
	until scenario.GetUntil,
) error {
	next, err := prepareAs(ctx, session, to, until.Call)
	if err != nil {
		return fmt.Errorf("call %q until: %w", until.Action, err)
	}
	deadline := time.Now().Add(until.Deadline)
	for {
		response, runErr := next.run(ctx)
		if runErr == nil {
			return captureResponse(session.Scope, to.capture, response)
		}
		retry := errors.Is(runErr, ErrUnexpected) && time.Now().Before(deadline) && ctx.Err() == nil
		if !retry {
			return fmt.Errorf("call %q until: %w", until.Action, runErr)
		}
	}
}
