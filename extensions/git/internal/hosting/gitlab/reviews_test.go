package gitlab_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/gitlab"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/internal/rest"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	requestPath = "projects/acme%2Fapp/merge_requests/4"
	draftsRead  = "glab api --hostname gitlab.com " + requestPath + "/draft_notes?per_page=100&page=1"
	diffsRead   = "glab api --hostname gitlab.com " + requestPath + "/diffs?per_page=100&page=1"
	approvals   = "glab api --hostname gitlab.com " + requestPath + "/approvals"
	twoHunks    = `[{"new_path":"a","old_path":"was","diff":"@@ -1,3 +1,4 @@\n one\n two\n+three\n four\n@@ -10,3 +11,2 @@\n-gone\n ten\n eleven\n"}]`
)

const (
	written   = " --header Content-Type: application/json --input -"
	posting   = "glab api --hostname gitlab.com " + requestPath
	drafting  = posting + "/draft_notes --method POST" + written
	publish   = posting + "/draft_notes/bulk_publish --method POST" + written
	discard   = posting + "/draft_notes/7 --method DELETE" + written
	approve   = posting + "/approve --method POST" + written
	unapprove = posting + "/unapprove --method POST" + written
)

func reviewReplies(exec *double.Exec) {
	exec.Ok(draftsRead, "[]")
	exec.Ok(diffsRead, twoHunks)
	exec.Ok(approvals, `{"user_has_approved":false,"user_can_approve":true}`)
	exec.Ok(drafting, `{"id":7}`)
	for _, empty := range []string{publish, discard, unapprove} {
		exec.Ok(empty, "")
	}
	exec.Ok(approve, `{}`)
}

type once struct {
	exec  *double.Exec
	key   string
	after int
}

func (o *once) Run(call run.Call) (
	out run.Output,
	err error,
) {
	out, err = o.exec.Run(call)
	if double.KeyOf(call) == o.key && o.exec.Count(o.key) > o.after {
		return run.Output{Stderr: "gh: 401 Unauthorized (HTTP 401)", ExitCode: 1}, nil
	}
	return out, err
}

type abortedCase struct {
	name    string
	arrange func(exec *double.Exec)
	failing string
	after   int
	review  request.Review
	kind    problem.ErrorKind
	undone  []string
}

func (tc abortedCase) run(t *testing.T) {
	exec := writable()
	tc.arrange(exec)
	client := rest.Client{Exec: &once{exec: exec, key: tc.failing, after: tc.after}, Site: fault.GitLab(), Cwd: "/repo", Host: "gitlab.com"}
	_, err := gitlab.New(client, "acme/app").PostReview(tc.review)
	requireKind(t, err, tc.kind)
	for _, key := range tc.undone {
		expect.Equal(t, exec.Count(key) > 0, true)
	}
	if tc.failing != publish {
		expect.Equal(t, exec.Count(publish), 0)
	}
}

func nothing(*double.Exec) {}

func TestAReviewStandsWholeOrNotAtAll(t *testing.T) {
	remarked := request.Review{Number: 4, Commit: "abc", Verdict: "comment", Text: "see", Remarks: []request.Remark{{Path: "a", Line: 3, Text: "r"}}}
	approving := request.Review{Number: 4, Commit: "abc", Verdict: "approve", Text: "ok"}
	cases := []abortedCase{
		{"the second draft fails", nothing, drafting, 1, remarked, problem.KindUnavailable, []string{discard}},
		{"the approval is refused", nothing, approve, 0, approving, problem.KindRefused, []string{discard}},
		{"publishing fails after approving", nothing, publish, 0, approving, problem.KindUnavailable, []string{unapprove, discard}},
		{"approved already", func(exec *double.Exec) {
			exec.Ok(approvals, `{"user_has_approved":true,"user_can_approve":false}`)
		}, "", 0, approving, problem.KindRefused, nil},
		{"may not approve", func(exec *double.Exec) {
			exec.Ok(approvals, `{"user_can_approve":false}`)
		}, "", 0, approving, problem.KindRefused, nil},
		{"drafts of their own are waiting", func(exec *double.Exec) {
			exec.Ok(draftsRead, `[{"id":1}]`)
		}, "", 0, remarked, problem.KindRefused, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
