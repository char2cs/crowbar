package github_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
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

func TestDetailHoldsTextCommentsFilesAndPatch(t *testing.T) {
	exec := signedIn()
	exec.Ok("gh api --hostname github.com repos/acme/api/pulls/2", `{"number":2,"title":"Mine","body":"why","user":{"login":"me"},"head":{"sha":"abc","repo":{"full_name":"acme/api"}}}`)
	exec.Ok("gh api --hostname github.com repos/acme/api/issues/2/comments"+onlyPage, `[{"id":1,"issue_url":"x/2","body":"a","user":{"login":"me"}}]`)
	exec.Ok("gh api --hostname github.com repos/acme/api/pulls/2/comments"+onlyPage, `[]`)
	exec.Ok("gh api --hostname github.com repos/acme/api/pulls/2/reviews"+onlyPage,
		`[{"id":8,"body":"fix this","state":"CHANGES_REQUESTED","html_url":"x/pull/2#v8","user":{"login":"eve"}},
		  {"id":9,"body":"","state":"APPROVED"},{"id":10,"body":"draft","state":"PENDING"}]`)
	exec.Ok("gh api --hostname github.com repos/acme/api/pulls/2/files"+onlyPage,
		`[{"filename":"a.go","status":"modified","patch":"@@ -1 +1 @@"},{"filename":"b.bin","status":"added"}]`)
	detail, err := forge(exec).Detail(2)
	expect.Equal(t, err, nil)
	expect.Equal(t, detail.Text, "why")
	expect.Equal(t, detail.Complete, true)
	expect.Equal(t, len(detail.Comments), 2)
	expect.Equal(t, detail.Comments[1], record.Comment{ID: "v8", Number: 2, On: "pull-request", Author: "eve", Text: "fix this", URL: "x/pull/2#v8"})
	expect.Equal(t, detail.Files, []record.File{{Path: "a.go", State: "modified"}, {Path: "b.bin", State: "added"}})
	expect.Equal(t, detail.Patch, "diff --git a/a.go b/a.go\n@@ -1 +1 @@\ndiff --git a/b.bin b/b.bin\n(no patch: a binary file, or one too large to show)\n")
}

func TestAFailedReadSaysWhy(t *testing.T) {
	exec := signedIn()
	exec.Exit(openPulls, "gh: Not Found (HTTP 404)")
	_, err := forge(exec).PullRequests(request.Query{})
	requireKind(t, err, problem.KindRefused)
}

func TestAnIssueIsNeverMerged(t *testing.T) {
	_, err := forge(signedIn()).Issues(request.Query{State: "merged"})
	requireKind(t, err, problem.KindInvalid)
}
