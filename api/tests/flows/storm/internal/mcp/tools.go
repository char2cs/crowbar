package mcp

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/prepare"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/route"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/suite"
)

func Tools(
	ctx context.Context,
	env link.Env,
	world scene.World,
	runner scene.Runner,
	server string,
) (
	err error,
) {
	endpoint, err := env.Endpoint()
	if err != nil {
		return fmt.Errorf("storm tools %s: %w", server, err)
	}
	session, err := Open(ctx, endpoint, runner, server)
	if err != nil {
		return fmt.Errorf("storm tools %s: %w", server, err)
	}
	tools, err := session.Tools(ctx)
	if err != nil {
		return fmt.Errorf("storm tools %s: %w", server, err)
	}
	if len(tools) == 0 {
		return fmt.Errorf("storm tools %s: %w", server, ErrMCPNoTool)
	}
	for _, tool := range tools {
		err = errors.Join(err, stormTool(ctx, env, world, session, tool))
	}
	return err
}

func stormTool(
	ctx context.Context,
	env link.Env,
	world scene.World,
	session *Session,
	tool route.Tool,
) error {
	id := session.next()
	arguments := Arguments(tool.Schema)
	first, err := session.Call(ctx, id, tool.Name, arguments)
	if err != nil {
		return fmt.Errorf("storm tool %s: first call: %w", tool.Name, err)
	}
	stored, err := prepare.Identities(ctx, env, world)
	if err != nil {
		return fmt.Errorf("storm tool %s: %w", tool.Name, err)
	}
	second, err := session.Call(ctx, id, tool.Name, arguments)
	if err != nil {
		return fmt.Errorf("storm tool %s: second call: %w", tool.Name, err)
	}
	again, err := prepare.Identities(ctx, env, world)
	if err != nil {
		return fmt.Errorf("storm tool %s: %w", tool.Name, err)
	}
	return errors.Join(suite.SameStored(tool.Name, stored, again), sameBody(tool.Name, first, second))
}

func sameBody(
	tool string,
	first []byte,
	second []byte,
) error {
	if bytes.Equal(first, second) {
		return nil
	}
	return fmt.Errorf("storm tool %s: first %s, second %s: %w", tool, first, second, link.ErrDiverged)
}

func Arguments(
	schema map[string]any,
) (
	arguments map[string]any,
) {
	arguments = map[string]any{}
	properties, _ := schema["properties"].(map[string]any)
	required, _ := schema["required"].([]any)
	for _, name := range required {
		key, _ := name.(string)
		property, _ := properties[key].(map[string]any)
		arguments[key] = sample(property)
	}
	return arguments
}

func sample(
	property map[string]any,
) any {
	if options, ok := property["enum"].([]any); ok && len(options) > 0 {
		return options[0]
	}
	switch property["type"] {
	case "integer", "number":
		if minimum, ok := property["minimum"].(float64); ok {
			return minimum
		}
		return 1
	case "boolean":
		return false
	case "array":
		return []any{}
	case "object":
		return map[string]any{}
	}
	return "storm"
}

var ErrMCPNoTool = errors.New("storm: the mcp server lists no tools")
