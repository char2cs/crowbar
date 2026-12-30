package github_test

import (
	"strconv"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const openPulls = "gh api --hostname github.com repos/acme/api/pulls?state=open&sort=created&direction=desc" + firstOne

const twoPulls = `[
{"number":2,"title":"Mine","html_url":"u2","draft":true,"user":{"login":"me"},"labels":[{"name":"bug"}],
 "head":{"ref":"fix","sha":"abc","repo":{"full_name":"acme/api"}},"base":{"ref":"main"},"body":null},
{"number":1,"title":"Theirs","html_url":"u1","user":{"login":"eve"},"labels":[],
 "head":{"ref":"feat","sha":"def","repo":{"full_name":"eve/api"}},"base":{"ref":"main"}}]`

func TestPullRequestsCarryWhoAndWhereFrom(t *testing.T) {
	exec := signedIn()
	exec.Ok(openPulls, twoPulls)
	list, err := forge(exec).PullRequests(request.Query{})
	expect.Equal(t, err, nil)
	expect.Equal(t, list, record.List[record.PullRequest]{Complete: true, Items: []record.PullRequest{
		{Number: 2, Title: "Mine", Author: "me", Mine: true, Draft: true, Branch: "fix", Labels: []string{"bug"}, Commit: "abc", URL: "u2"},
		{Number: 1, Title: "Theirs", Author: "eve", Fork: true, Branch: "feat", Labels: []string{}, Commit: "def", URL: "u1"},
	}})
}

type numbersCase struct {
	name  string
	query request.Query
	key   string
	body  string
	want  []int
}

func (tc numbersCase) run(t *testing.T) {
	exec := signedIn()
	exec.Ok(tc.key, tc.body)
	list, err := forge(exec).PullRequests(tc.query)
	expect.Equal(t, err, nil)
	got := []int{}
	for _, found := range list.Items {
		got = append(got, found.Number)
	}
	expect.Equal(t, got, tc.want)
}

func TestPullRequestsAreFiltered(t *testing.T) {
	closed := "gh api --hostname github.com repos/acme/api/pulls?state=closed&sort=created&direction=desc" + firstOne
	cases := []numbersCase{
		{"labels", request.Query{Labels: []string{"bug"}}, openPulls, twoPulls, []int{2}},
		{"merged only", request.Query{State: "merged"}, closed, `[{"number":3,"merged_at":"2026-01-01"},{"number":4}]`, []int{3}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAStateNobodyKnowsIsRefused(t *testing.T) {
	_, err := forge(signedIn()).PullRequests(request.Query{State: "--paginate"})
	requireKind(t, err, problem.KindInvalid)
}

func TestIssuesLeaveOutPullRequests(t *testing.T) {
	exec := signedIn()
	exec.Ok("gh api --hostname github.com repos/acme/api/issues?state=all&sort=created&direction=desc&labels=a+b%2Cc"+firstOne,
		`[{"number":7,"title":"Bug","html_url":"i7","user":{"login":"me"},"labels":[{"name":"c"}]},{"number":8,"pull_request":{}}]`)
	list, err := forge(exec).Issues(request.Query{State: "all", Labels: []string{"a b", "c"}})
	expect.Equal(t, err, nil)
	expect.Equal(t, list.Items, []record.Issue{{Number: 7, Title: "Bug", Author: "me", Mine: true, Labels: []string{"c"}, URL: "i7"}})
}

func commented() *double.Exec {
	exec := signedIn()
	exec.Ok("gh api --hostname github.com repos/acme/api/issues/comments?sort=created&direction=desc"+firstOne,
		`[{"id":3000000001,"issue_url":"x/issues/7","html_url":"c1","body":"hi","user":{"login":"eve"}},
		  {"id":2,"issue_url":"x/issues/9","html_url":"x/pull/9#c2","body":"own","user":{"login":"me"}}]`)
	exec.Ok("gh api --hostname github.com repos/acme/api/pulls/comments?sort=created&direction=desc"+firstOne,
		`[{"id":5,"pull_request_url":"x/pulls/9","html_url":"r5","body":"line","user":{"login":"eve"}}]`)
	exec.Ok("gh api --hostname github.com repos/acme/api/issues?state=open&sort=created&direction=desc"+firstOne, `[{"number":9,"pull_request":{}}]`)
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
		{"others", request.Query{}, []string{"c3000000001 on 7", "r5 on 9"}},
		{"mine too", request.Query{Mine: true}, []string{"c3000000001 on 7", "c2 on 9", "r5 on 9"}},
		{"by state", request.Query{State: "open"}, []string{"r5 on 9"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestDetailHoldsTextCommentsFilesAndPatch(t *testing.T) {
	exec := signedIn()
	exec.Ok("gh api --hostname github.com repos/acme/api/pulls/2", `{"number":2,"title":"Mine","body":"why","user":{"login":"me"},"head":{"sha":"abc","repo":{"full_name":"acme/api"}}}`)
	exec.Ok("gh api --hostname github.com repos/acme/api/issues/2/comments"+onlyPage, `[{"id":1,"issue_url":"x/2","body":"a","user":{"login":"me"}}]`)
	exec.Ok("gh api --hostname github.com repos/acme/api/pulls/2/comments"+onlyPage, `[]`)
	exec.Ok("gh api --hostname github.com repos/acme/api/pulls/2/files"+onlyPage,
		`[{"filename":"a.go","status":"modified","patch":"@@ -1 +1 @@"},{"filename":"b.bin","status":"added"}]`)
	detail, err := forge(exec).Detail(2)
	expect.Equal(t, err, nil)
	expect.Equal(t, detail.Text, "why")
	expect.Equal(t, detail.Complete, true)
	expect.Equal(t, len(detail.Comments), 1)
	expect.Equal(t, detail.Files, []record.File{{Path: "a.go", State: "modified"}, {Path: "b.bin", State: "added"}})
	expect.Equal(t, detail.Patch, "diff --git a/a.go b/a.go\n@@ -1 +1 @@\ndiff --git a/b.bin b/b.bin\n(no patch: a binary file, or one too large to show)\n")
}

func TestAFailedReadSaysWhy(t *testing.T) {
	exec := signedIn()
	exec.Exit(openPulls, "gh: Not Found (HTTP 404)")
	_, err := forge(exec).PullRequests(request.Query{})
	requireKind(t, err, problem.KindRefused)
}

func TestCommentsSayWhatTheyAreOn(t *testing.T) {
	list, err := forge(commented()).Comments(request.Query{Mine: true})
	expect.Equal(t, err, nil)
	got := []string{}
	for _, found := range list.Items {
		got = append(got, found.On)
	}
	expect.Equal(t, got, []string{"issue", "pull-request", "pull-request"})
}
