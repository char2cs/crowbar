package github_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
)

const asking = "gh api --hostname github.com graphql --method POST --header Content-Type: application/json --input -"

func commented() *double.Exec {
	exec := signedIn()
	exec.Ok("gh api --hostname github.com repos/acme/api/issues/comments?sort=created&direction=desc"+firstOne,
		`[{"id":3000000001,"issue_url":"x/issues/7","html_url":"c1","body":"hi","user":{"login":"eve"}},
		  {"id":2,"issue_url":"x/issues/9","html_url":"x/pull/9#c2","body":"own","user":{"login":"me"}}]`)
	exec.Ok("gh api --hostname github.com repos/acme/api/pulls/comments?sort=created&direction=desc"+firstOne,
		`[{"id":5,"pull_request_url":"x/pulls/9","html_url":"r5","body":"line","user":{"login":"eve"}}]`)
	exec.Ok("gh api --hostname github.com repos/acme/api/issues?state=open&sort=created&direction=desc"+firstOne, `[{"number":9,"pull_request":{}}]`)
	exec.Ok("gh api --hostname github.com repos/acme/api/issues?state=closed&sort=created&direction=desc"+firstOne,
		`[{"number":9,"pull_request":{"merged_at":"2026-01-01"}},{"number":7}]`)
	exec.Ok(asking, `{"data":{"repository":{"pullRequests":{"pageInfo":{"hasNextPage":false},"nodes":[{"number":9,"reviews":{"pageInfo":{"hasNextPage":false},"nodes":[
		{"databaseId":6,"body":"needs work","state":"CHANGES_REQUESTED","url":"v6","author":{"login":"eve"}},
		{"databaseId":7,"body":"","state":"APPROVED","url":"v7","author":{"login":"eve"}}]}}]}}}}`)
	return exec
}

type commentsCase struct {
	name  string
	query request.Query
	want  []string
}

func (tc commentsCase) run(t *testing.T) {
	list, err := forge(commented()).Comments(tc.query)
	expect.Equal(t, err, nil)
	got := []string{}
	for _, found := range list.Items {
		got = append(got, found.ID+" on "+strconv.Itoa(found.Number))
	}
	expect.Equal(t, got, tc.want)
}

func TestCommentsLeaveOutTheirOwnUnlessAsked(t *testing.T) {
	cases := []commentsCase{
		{"others", request.Query{}, []string{"c3000000001 on 7", "r5 on 9", "v6 on 9"}},
		{"mine too", request.Query{Mine: true}, []string{"c3000000001 on 7", "c2 on 9", "r5 on 9", "v6 on 9"}},
		{"by state", request.Query{State: "open"}, []string{"r5 on 9", "v6 on 9"}},
		{"merged", request.Query{State: "merged"}, []string{"r5 on 9", "v6 on 9"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestCommentsSayWhatTheyAreOn(t *testing.T) {
	list, err := forge(commented()).Comments(request.Query{Mine: true})
	expect.Equal(t, err, nil)
	got := []string{}
	for _, found := range list.Items {
		got = append(got, found.On)
	}
	expect.Equal(t, got, []string{"issue", "pull-request", "pull-request", "pull-request"})
}

func TestOnlyTheCommentsThatAreAnsweredCountAgainstTheLimit(t *testing.T) {
	exec := commented()
	full := "[" + strings.TrimSuffix(strings.Repeat(`{"id":1,"issue_url":"x/1","user":{"login":"eve"}},`, 100), ",") + "]"
	for number := 1; number <= 12; number++ {
		exec.Ok("gh api --hostname github.com repos/acme/api/issues/comments?sort=created&direction=desc&per_page=100&page="+strconv.Itoa(number), full)
	}
	exec.Ok("gh api --hostname github.com repos/acme/api/issues/comments?sort=created&direction=desc&per_page=100&page=13", "[]")
	list, err := forge(exec).Comments(request.Query{State: "open"})
	expect.Equal(t, err, nil)
	expect.Equal(t, list.Complete, true)
	expect.Equal(t, len(list.Items), 2)
}
