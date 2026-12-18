package run

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/fake/forge/internal/fixture"
	"github.com/char2cs/crowbar/api/tests/flows/fake/forge/internal/invocation"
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
	env invocation.Environment,
	fixtures fixture.Fixtures,
	args invocation.Arguments,
) (
	err error,
) {
	var data fixture.MergeRequestData
	if err = fixtures.Load(mergeRequestsFixture, &data); err != nil {
		return err
	}
	if args.Starts(verbAPI) {
		return glabAPI(env, data, args)
	}
	if args.Starts(verbMR, verbList) {
		return glabList(env, data, args)
	}
	return invocation.UnsupportedError{Name: env.Name, Args: args}
}

func glabAPI(
	env invocation.Environment,
	data fixture.MergeRequestData,
	args invocation.Arguments,
) (
	err error,
) {
	if !strings.HasSuffix(args.At(1), protectedBranchesSuffix) {
		_, err = fmt.Fprintln(env.Stdout)
		return err
	}
	_, err = fmt.Fprintln(env.Stdout, fixture.ProtectedOrDefault(data.Protected))
	return err
}

func glabList(
	env invocation.Environment,
	data fixture.MergeRequestData,
	args invocation.Arguments,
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
