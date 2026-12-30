package gitlab_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const openRequests = "glab api --hostname gitlab.com projects/acme%2Fapp/merge_requests?state=opened&order_by=created_at&sort=desc" + firstOne

const oneRequest = `{"iid":4,"title":"T","web_url":"w","draft":true,"author":{"username":"me"},"labels":["bug"],
"source_branch":"feat","target_branch":"main","sha":"abc","source_project_id":1,"target_project_id":2,"description":"why"}`

func TestPullRequestsAreMergeRequests(t *testing.T) {
	exec := signedIn()
	exec.Ok(openRequests, "["+oneRequest+"]")
	list, err := forge(exec).PullRequests(request.Query{})
	expect.Equal(t, err, nil)
	expect.Equal(t, list, record.List[record.PullRequest]{Complete: true, Items: []record.PullRequest{
		{Number: 4, Title: "T", Author: "me", Mine: true, Fork: true, Draft: true, Branch: "feat", Labels: []string{"bug"}, Commit: "abc", URL: "w"},
	}})
}

func TestIssuesAreAskedForByStateAndLabels(t *testing.T) {
	exec := signedIn()
	exec.Ok("glab api --hostname gitlab.com projects/acme%2Fapp/issues?order_by=created_at&sort=desc&labels=a%2Cb"+firstOne,
		`[{"iid":2,"title":"I","web_url":"u","author":{"username":"eve"},"labels":null}]`)
	list, err := forge(exec).Issues(request.Query{State: "all", Labels: []string{"a", "b"}})
	expect.Equal(t, err, nil)
	expect.Equal(t, list.Items, []record.Issue{{Number: 2, Title: "I", Author: "eve", Labels: []string{}, URL: "u"}})
}

func TestAStateNobodyKnowsIsRefused(t *testing.T) {
	_, err := forge(signedIn()).PullRequests(request.Query{State: "x"})
	requireKind(t, err, problem.KindInvalid)
}

func commented() *double.Exec {
	exec := signedIn()
	exec.Ok("glab api --hostname gitlab.com projects/acme%2Fapp", `{"web_url":"https://gitlab.com/a/b"}`)
	exec.Ok("glab api --hostname gitlab.com projects/acme%2Fapp/events?action=commented&target_type=note&sort=desc"+firstOne, `[
	{"note":{"id":1,"body":"one","noteable_type":"MergeRequest","noteable_iid":4,"author":{"username":"eve"}}},
	{"note":{"id":2,"body":"two","noteable_type":"Issue","noteable_iid":4,"author":{"username":"me"}}},
	{"note":{"id":9,"body":"on a commit","noteable_type":"Commit","author":{"username":"eve"}}},
	{"note":{"id":3,"body":"sys","system":true,"author":{"username":"eve"}}},
	{}]`)
	exec.Ok("glab api --hostname gitlab.com projects/acme%2Fapp/merge_requests?state=opened&order_by=created_at&sort=desc"+firstOne, `[]`)
	exec.Ok("glab api --hostname gitlab.com projects/acme%2Fapp/merge_requests?state=merged&order_by=created_at&sort=desc"+firstOne, `[{"iid":4}]`)
	exec.Ok("glab api --hostname gitlab.com projects/acme%2Fapp/issues?state=opened&order_by=created_at&sort=desc"+firstOne, `[{"iid":4}]`)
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
		got = append(got, found.URL)
	}
	expect.Equal(t, got, tc.want)
}

func TestCommentsLeaveOutTheirOwnUnlessAsked(t *testing.T) {
	onRequest, onIssue := "https://gitlab.com/a/b/-/merge_requests/4#note_1", "https://gitlab.com/a/b/-/issues/4#note_2"
	cases := []commentsCase{
		{"others", request.Query{}, []string{onRequest}},
		{"mine too", request.Query{Mine: true}, []string{onRequest, onIssue}},
		{"by state", request.Query{State: "open", Mine: true}, []string{onIssue}},
		{"merged is only merge requests", request.Query{State: "merged", Mine: true}, []string{onRequest}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestDetailHoldsTextCommentsFilesAndPatch(t *testing.T) {
	exec := signedIn()
	exec.Ok("glab api --hostname gitlab.com projects/acme%2Fapp/merge_requests/4", oneRequest)
	exec.Ok("glab api --hostname gitlab.com projects/acme%2Fapp", `{"web_url":"P"}`)
	exec.Ok("glab api --hostname gitlab.com projects/acme%2Fapp/merge_requests/4/notes?sort=asc"+firstOne,
		`[{"id":1,"body":"a","author":{"username":"eve"}},{"id":2,"system":true}]`)
	exec.Ok("glab api --hostname gitlab.com projects/acme%2Fapp/merge_requests/4/diffs"+onlyPage,
		`[{"new_path":"a","diff":"@@","new_file":true},{"new_path":"b","deleted_file":true},{"new_path":"c","renamed_file":true,"diff":"@@"},{"new_path":"d","diff":"@@"}]`)
	detail, err := forge(exec).Detail(4)
	expect.Equal(t, err, nil)
	expect.Equal(t, detail.Text, "why")
	expect.Equal(t, detail.Complete, true)
	expect.Equal(t, detail.Comments, []record.Comment{{ID: "n1", Number: 4, On: "pull-request", Author: "eve", Text: "a", URL: "P/-/merge_requests/4#note_1"}})
	expect.Equal(t, detail.Files, []record.File{{Path: "a", State: "added"}, {Path: "b", State: "removed"}, {Path: "c", State: "renamed"}, {Path: "d", State: "modified"}})
	expect.Equal(t, detail.Patch, "diff --git a/a b/a\n@@\ndiff --git a/b b/b\n(no patch: a binary file, or one too large to show)\ndiff --git a/c b/c\n@@\ndiff --git a/d b/d\n@@\n")
}

func TestAnIssueIsNeverMerged(t *testing.T) {
	_, err := forge(signedIn()).Issues(request.Query{State: "merged"})
	requireKind(t, err, problem.KindInvalid)
}
