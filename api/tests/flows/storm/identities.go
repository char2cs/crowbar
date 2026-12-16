package storm

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

const (
	identityKey = "id"
	nameKey     = "name"
	pathKey     = "path"
)

type listing struct {
	action string
	args   map[string]any
	fields []string
	whole  bool
}

func Identities(
	ctx context.Context,
	env Env,
	world World,
) (
	seen []string,
	err error,
) {
	space := map[string]any{"projectId": world.SpaceID}
	listings := []listing{
		{action: "space.list", fields: []string{identityKey}},
		{action: "home.thread.list", args: space, fields: []string{identityKey}},
		{action: "home.folder.list", args: space, fields: []string{identityKey}},
		{action: "home.file.tree", args: space, fields: []string{pathKey, nameKey}},
		{action: "home.terminal.list", args: space, fields: []string{identityKey}},
		{action: "extension.list", whole: true},
		{action: "client.list", fields: []string{identityKey}},
		{action: "settings.chat.descriptors", fields: []string{identityKey}},
	}
	for _, read := range listings {
		entries, listErr := listed(ctx, env, read)
		if listErr != nil {
			return nil, listErr
		}
		seen = append(seen, entries...)
	}
	return seen, nil
}

func Observe(
	ctx context.Context,
	env Env,
	action string,
	args map[string]any,
) (
	entries []string,
	err error,
) {
	return listed(ctx, env, listing{action: action, args: args, whole: true})
}

func listed(
	ctx context.Context,
	env Env,
	read listing,
) (
	entries []string,
	err error,
) {
	request, err := env.Resolver.Resolve(engine.V1, read.action, read.args)
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", read.action, err)
	}
	response, err := env.Caller.Do(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", read.action, err)
	}
	entries = []string{read.action + ":" + strconv.Itoa(response.Status)}
	if read.whole {
		return append(entries, read.action+" "+string(response.Body)), nil
	}
	var decoded any
	if json.Unmarshal(response.Body, &decoded) != nil {
		return entries, nil
	}
	found := collectFields(decoded, read.fields, nil)
	slices.Sort(found)
	for _, value := range slices.Compact(found) {
		entries = append(entries, read.action+" "+value)
	}
	return entries, nil
}

func collectFields(
	node any,
	fields []string,
	into []string,
) []string {
	switch value := node.(type) {
	case map[string]any:
		for _, field := range fields {
			if text, ok := value[field].(string); ok {
				into = append(into, text)
			}
		}
		for _, child := range value {
			into = collectFields(child, fields, into)
		}
	case []any:
		for _, child := range value {
			into = collectFields(child, fields, into)
		}
	}
	return into
}

func Named(
	body []byte,
	name string,
) (
	count int,
	err error,
) {
	var decoded any
	if err = json.Unmarshal(body, &decoded); err != nil {
		return 0, fmt.Errorf("named %q: %w", name, err)
	}
	return countNamed(decoded, name), nil
}

func countNamed(
	node any,
	name string,
) (
	count int,
) {
	switch value := node.(type) {
	case map[string]any:
		if value[nameKey] == name {
			count++
		}
		for _, child := range value {
			count += countNamed(child, name)
		}
	case []any:
		for _, child := range value {
			count += countNamed(child, name)
		}
	}
	return count
}

func FolderStates(
	body []byte,
) (
	states []string,
	err error,
) {
	var tree struct {
		Folders []struct {
			State struct {
				Kind string `json:"kind"`
			} `json:"state"`
		} `json:"folders"`
	}
	if err = json.Unmarshal(body, &tree); err != nil {
		return nil, fmt.Errorf("folder states: %w", err)
	}
	for _, folder := range tree.Folders {
		states = append(states, folder.State.Kind)
	}
	return states, nil
}
