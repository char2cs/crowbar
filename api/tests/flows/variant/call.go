package variant

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const fixturePrefix = "fixture."

func callAPI(
	ctx context.Context,
	session Session,
	to destination,
	call scenario.Call,
) error {
	target, err := session.target(to.host)
	if err != nil {
		return fmt.Errorf("call %q: %w", call.Action, err)
	}
	args, err := session.Scope.ExpandMap(call.Args)
	if err != nil {
		return fmt.Errorf("call %q: %w", call.Action, err)
	}
	expect, err := session.Scope.ExpandMap(call.Expect)
	if err != nil {
		return fmt.Errorf("call %q: %w", call.Action, err)
	}
	request, err := session.Resolver.Resolve(session.Version, call.Action, args)
	if err != nil {
		return fmt.Errorf("call %q: %w", call.Action, err)
	}
	response, err := target.Link.Do(ctx, request)
	if err != nil {
		return fmt.Errorf("call %q: %w", call.Action, err)
	}
	if err = expectResponse(response, expect); err != nil {
		return fmt.Errorf("call %q: %w", call.Action, err)
	}
	return captureResponse(session.Scope, to.capture, response)
}

func captureResponse(
	scope *Scope,
	pointers map[string]string,
	response client.Response,
) error {
	if len(pointers) == 0 {
		return nil
	}
	var payload json.RawMessage
	if err := response.Data(&payload); err != nil {
		return fmt.Errorf("capture response: %w", err)
	}
	return capture(scope, pointers, payload)
}

func callCLI(
	ctx context.Context,
	session Session,
	to destination,
	call scenario.CLICall,
) error {
	target, err := session.target(to.host)
	if err != nil {
		return fmt.Errorf("cli %v: %w", call.Args, err)
	}
	args, err := session.Scope.ExpandTexts(call.Args)
	if err != nil {
		return fmt.Errorf("cli %v: %w", call.Args, err)
	}
	stdin, err := stdinOf(session.Scope, call.Stdin)
	if err != nil {
		return fmt.Errorf("cli %v: %w", args, err)
	}
	result, err := target.Commands.Run(ctx, stdin, args...)
	if err != nil {
		return fmt.Errorf("cli %v: %w", args, err)
	}
	stdout, err := session.Scope.ExpandText(call.Stdout)
	if err != nil {
		return fmt.Errorf("cli %v: %w", args, err)
	}
	if err = expectCommand(result, call.Exit, stdout, call.Stderr); err != nil {
		return fmt.Errorf("cli %v: %w", args, err)
	}
	return capture(session.Scope, to.capture, []byte(result.Stdout))
}

func stdinOf(
	scope *Scope,
	text string,
) (
	stdin string,
	err error,
) {
	expanded, err := scope.ExpandText(text)
	if err != nil {
		return "", err
	}
	names := scenario.References(text)
	if len(names) != 1 || text != scenario.Reference(names[0]) {
		return expanded, nil
	}
	if _, isFixture := scenario.IsFixtureReference(names[0]); !isFixture {
		return expanded, nil
	}
	content, err := scope.ReadFixture(strings.TrimPrefix(names[0], fixturePrefix))
	if err != nil {
		return "", fmt.Errorf("read stdin fixture: %w", err)
	}
	return content, nil
}
