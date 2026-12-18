package run

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/fake/forge/internal/fixture"
	"github.com/char2cs/crowbar/api/tests/flows/fake/forge/internal/invocation"
)

const (
	pullRequestsFixture = "pull-requests.json"
	branchesSuffix      = "/branches"
	repositoryPrefix    = "repos/"
	headFlag            = "--head"
	jsonFlag            = "--json"
	defaultPRState      = "open"
	statesAll           = "ALL"
	fieldSeparator      = ","
	keyHeadRef          = "headRefName"
)

func gh(
	env invocation.Environment,
	fixtures fixture.Fixtures,
	args invocation.Arguments,
) (
	err error,
) {
	var data fixture.PullRequestData
	if err = fixtures.Load(pullRequestsFixture, &data); err != nil {
		return err
	}
	user := data.Identity()
	switch {
	case args.Starts(verbAPI, verbUser):
		return json.NewEncoder(env.Stdout).Encode(user)
	case args.Starts(verbAPI) && strings.HasSuffix(args.At(1), branchesSuffix):
		_, err = fmt.Fprintln(env.Stdout, fixture.ProtectedOrDefault(data.Protected))
		return err
	case args.Starts(verbAPI) && strings.HasPrefix(args.At(1), repositoryPrefix):
		_, err = fmt.Fprintln(env.Stdout, user.AvatarURL)
		return err
	case args.Starts(verbPR, verbList):
		return ghList(env, data, args)
	}
	return invocation.UnsupportedError{Name: env.Name, Args: args}
}

func ghList(
	env invocation.Environment,
	data fixture.PullRequestData,
	args invocation.Arguments,
) (
	err error,
) {
	head := args.Flag(headFlag, "")
	state := strings.ToUpper(args.Flag(stateFlag, defaultPRState))
	fields := strings.Split(args.Flag(jsonFlag, ""), fieldSeparator)
	listed := []map[string]any{}
	for _, request := range data.PullRequests {
		byHead := head == "" || request[keyHeadRef] == head
		byState := state == statesAll || request[keyState] == state
		if byHead && byState {
			listed = append(listed, project(request, fields))
		}
	}
	return json.NewEncoder(env.Stdout).Encode(listed)
}

func project(
	request map[string]any,
	fields []string,
) (
	picked map[string]any,
) {
	picked = make(map[string]any, len(fields))
	for _, field := range fields {
		picked[field] = request[field]
	}
	return picked
}
