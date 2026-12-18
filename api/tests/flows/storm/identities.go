package storm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

const (
	identityKey  = "id"
	nameKey      = "name"
	pathKey      = "path"
	versionKey   = "version"
	versionParam = `\?v=\d+`
)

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
		{action: "space.list", list: listFields(identityKey)},
		{action: "home.thread.list", args: space, list: listFields(identityKey)},
		{action: "home.folder.list", args: space, list: listFields(identityKey)},
		{action: "home.file.tree", args: space, list: listFields(pathKey, nameKey)},
		{action: "home.terminal.list", args: space, list: listFields(identityKey)},
		{action: "extension.list", list: listWhole},
		{action: "client.list", list: listFields(identityKey)},
		{action: "settings.chat.descriptors", list: listFields(identityKey)},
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
	return listed(ctx, env, listing{action: action, args: args, list: listUnversioned})
}

func listed(
	ctx context.Context,
	env Env,
	read listing,
) (
	entries []string,
	err error,
) {
	request, err := env.Resolver.Resolve(daemon.V1, read.action, read.args)
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", read.action, err)
	}
	response, err := env.Caller.Do(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", read.action, err)
	}
	entries = []string{read.action + ":" + strconv.Itoa(response.Status)}
	return append(entries, read.list(read.action, response.Body)...), nil
}

func listWhole(
	action string,
	body []byte,
) []string {
	return []string{action + " " + string(body)}
}

func listUnversioned(
	action string,
	body []byte,
) []string {
	var decoded any
	if json.Unmarshal(body, &decoded) != nil {
		return listWhole(action, body)
	}
	stable, err := json.Marshal(withoutVersions(decoded))
	if err != nil {
		return listWhole(action, body)
	}
	return listWhole(action, regexp.MustCompile(versionParam).ReplaceAll(stable, nil))
}

func withoutVersions(
	node any,
) any {
	switch value := node.(type) {
	case map[string]any:
		delete(value, versionKey)
		for _, child := range value {
			withoutVersions(child)
		}
	case []any:
		for _, child := range value {
			withoutVersions(child)
		}
	}
	return node
}

func listFields(
	fields ...string,
) func(
	action string,
	body []byte,
) []string {
	return func(
		action string,
		body []byte,
	) (
		entries []string,
	) {
		var decoded any
		if json.Unmarshal(body, &decoded) != nil {
			return nil
		}
		found := collectFields(decoded, fields, nil)
		slices.Sort(found)
		for _, value := range slices.Compact(found) {
			entries = append(entries, action+" "+value)
		}
		return entries
	}
}

func namedStrings(
	object map[string]any,
	fields []string,
) (
	texts []string,
) {
	for _, field := range fields {
		if text, ok := object[field].(string); ok {
			texts = append(texts, text)
		}
	}
	return texts
}

func collectFields(
	node any,
	fields []string,
	into []string,
) []string {
	switch value := node.(type) {
	case map[string]any:
		into = append(into, namedStrings(value, fields)...)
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
		Data struct {
			Folders []struct {
				State struct {
					Kind string `json:"kind"`
				} `json:"state"`
			} `json:"folders"`
		} `json:"data"`
	}
	if err = json.Unmarshal(body, &tree); err != nil {
		return nil, fmt.Errorf("folder states: %w", err)
	}
	for _, folder := range tree.Data.Folders {
		states = append(states, folder.State.Kind)
	}
	return states, nil
}

var ErrNoRepoFolder = errors.New("storm: the tree holds no top-level folder")

func RepoFolder(
	body []byte,
) (
	id string,
	err error,
) {
	var tree struct {
		Data struct {
			Folders []struct {
				ID       string  `json:"id"`
				ParentID *string `json:"parentId"`
			} `json:"folders"`
		} `json:"data"`
	}
	if err = json.Unmarshal(body, &tree); err != nil {
		return "", fmt.Errorf("repo folder: %w", err)
	}
	for _, folder := range tree.Data.Folders {
		if folder.ParentID == nil {
			return folder.ID, nil
		}
	}
	return "", ErrNoRepoFolder
}
