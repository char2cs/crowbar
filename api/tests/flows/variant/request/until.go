package request

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

func CallAPIUntil(
	ctx context.Context,
	session stage.Session,
	to Destination,
	until invoke.GetUntil,
) error {
	next, err := PrepareAs(ctx, session, to, until.Call)
	if err != nil {
		return fmt.Errorf("call %q until: %w", until.Action, err)
	}
	deadline := time.Now().Add(until.Deadline)
	for {
		response, runErr := next.run(ctx)
		if runErr == nil {
			return captureResponse(session.Scope, to.Capture, response)
		}
		retry := errors.Is(runErr, ledger.ErrUnexpected) && time.Now().Before(deadline) && ctx.Err() == nil
		if !retry {
			return fmt.Errorf("call %q until: %w", until.Action, runErr)
		}
	}
}
