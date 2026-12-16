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
)

func Identities(
	ctx context.Context,
	env Env,
	world World,
) (
	seen []string,
	err error,
) {
	listings := []struct {
		action string
		args   map[string]any
	}{
		{action: "space.list"},
		{action: "home.thread.list", args: map[string]any{"projectId": world.SpaceID}},
		{action: "home.folder.list", args: map[string]any{"projectId": world.SpaceID}},
	}
	for _, listing := range listings {
		entries, listErr := listed(ctx, env, listing.action, listing.args)
		if listErr != nil {
			return nil, listErr
		}
		seen = append(seen, entries...)
	}
	return seen, nil
}

func listed(
	ctx context.Context,
	env Env,
	action string,
	args map[string]any,
) (
	entries []string,
	err error,
) {
	request, err := env.Resolver.Resolve(engine.V1, action, args)
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", action, err)
	}
	response, err := env.Caller.Do(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", action, err)
	}
	entries = []string{action + ":" + strconv.Itoa(response.Status)}
	var decoded any
	if json.Unmarshal(response.Body, &decoded) != nil {
		return entries, nil
	}
	ids := collectIDs(decoded, nil)
	slices.Sort(ids)
	for _, id := range slices.Compact(ids) {
		entries = append(entries, action+" "+id)
	}
	return entries, nil
}

func collectIDs(
	node any,
	into []string,
) []string {
	switch value := node.(type) {
	case map[string]any:
		if id, ok := value[identityKey].(string); ok {
			into = append(into, id)
		}
		for _, child := range value {
			into = collectIDs(child, into)
		}
	case []any:
		for _, child := range value {
			into = collectIDs(child, into)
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
