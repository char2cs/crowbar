package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func callAPI(
	ctx context.Context,
	session Session,
	call scenario.Call,
) error {
	request, err := session.Resolver.Resolve(session.Version, call.Action, call.Args)
	if err != nil {
		return fmt.Errorf("call %q: %w", call.Action, err)
	}
	response, err := session.Link.Do(ctx, request)
	if err != nil {
		return fmt.Errorf("call %q: %w", call.Action, err)
	}
	if err = expectResponse(response, call.Expect); err != nil {
		return fmt.Errorf("call %q: %w", call.Action, err)
	}
	return nil
}

func callCLI(
	ctx context.Context,
	session Session,
	call scenario.CLICall,
) error {
	result, err := session.Commands.Run(ctx, call.Args...)
	if err != nil {
		return fmt.Errorf("cli %v: %w", call.Args, err)
	}
	if err = expectCommand(result, call.Exit, call.Stdout); err != nil {
		return fmt.Errorf("cli %v: %w", call.Args, err)
	}
	return nil
}
