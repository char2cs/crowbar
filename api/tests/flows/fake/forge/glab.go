package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

const (
	protectedBranchesSuffix = "protected_branches"
	mergeRequestsFixture    = "merge-requests.json"
	sourceBranchFlag        = "--source-branch"
	stateFlag               = "--state"
	stateAll                = "all"
	keySourceBranch         = "source_branch"
	keyState                = "state"
)

func glab(
	env Environment,
	fixtures Fixtures,
	args Arguments,
) (
	err error,
) {
	var data mergeRequestData
	if err = fixtures.Load(mergeRequestsFixture, &data); err != nil {
		return err
	}
	if args.Starts(verbAPI) {
		return glabAPI(env, data, args)
	}
	if args.Starts(verbMR, verbList) {
		return glabList(env, data, args)
	}
	return UnsupportedError{Name: env.Name, Args: args}
}

func glabAPI(
	env Environment,
	data mergeRequestData,
	args Arguments,
) (
	err error,
) {
	if !strings.HasSuffix(args.At(1), protectedBranchesSuffix) {
		_, err = fmt.Fprintln(env.Stdout)
		return err
	}
	_, err = fmt.Fprintln(env.Stdout, protectedOrDefault(data.Protected))
	return err
}

func glabList(
	env Environment,
	data mergeRequestData,
	args Arguments,
) (
	err error,
) {
	source := args.Flag(sourceBranchFlag, "")
	state := args.Flag(stateFlag, stateAll)
	matched := []map[string]any{}
	for _, request := range data.MergeRequests {
		bySource := source == "" || request[keySourceBranch] == source
		byState := state == stateAll || request[keyState] == state
		if bySource && byState {
			matched = append(matched, request)
		}
	}
	return json.NewEncoder(env.Stdout).Encode(matched)
}
