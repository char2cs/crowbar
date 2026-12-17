package variant

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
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
	next, err := prepareAs(ctx, session, to, call)
	if err != nil {
		return fmt.Errorf("call %q: %w", call.Action, err)
	}
	response, err := next.run(ctx)
	if err != nil {
		return fmt.Errorf("call %q: %w", call.Action, err)
	}
	return captureResponse(session.Scope, to.capture, response)
}

func prepareCall(
	session Session,
	to destination,
	call scenario.Call,
) (
	next attempt,
	err error,
) {
	target, err := session.target(to.host)
	if err != nil {
		return attempt{}, err
	}
	request, err := requestOf(session, call)
	if err != nil {
		return attempt{}, err
	}
	expect, contains, ordered, err := expectationsOf(session.Scope, call)
	if err != nil {
		return attempt{}, err
	}
	return attempt{link: target.Link, request: request, expect: expect, contains: contains, ordered: ordered}, nil
}

func requestOf(
	session Session,
	call scenario.Call,
) (
	request binding.Request,
	err error,
) {
	args, err := session.Scope.ExpandMap(call.Args)
	if err != nil {
		return request, err
	}
	if request, err = session.Resolver.Resolve(session.Version, call.Action, args); err != nil {
		return request, err
	}
	for name, value := range call.Headers {
		text, expandErr := session.Scope.ExpandText(value)
		if expandErr != nil {
			return binding.Request{}, expandErr
		}
		if request.Header == nil {
			request.Header = http.Header{}
		}
		request.Header.Set(name, text)
	}
	return request, nil
}

func expectationsOf(
	scope *Scope,
	call scenario.Call,
) (
	expect map[string]any,
	contains map[string]any,
	ordered map[string]any,
	err error,
) {
	if expect, err = scope.ExpandMap(call.Expect); err != nil {
		return nil, nil, nil, err
	}
	if contains, err = scope.ExpandMap(call.Contains); err != nil {
		return nil, nil, nil, err
	}
	if ordered, err = scope.ExpandMap(call.Ordered); err != nil {
		return nil, nil, nil, err
	}
	return expect, contains, ordered, nil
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
