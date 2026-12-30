package gitlab_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/port"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	requestFour = "glab api --hostname gitlab.com projects/acme%2Fapp/merge_requests/4"
	issueFour   = "glab api --hostname gitlab.com projects/acme%2Fapp/issues?iids%5B%5D=4" + firstOne
	issueFive   = "glab api --hostname gitlab.com projects/acme%2Fapp/issues?iids%5B%5D=5" + firstOne
	foundFour   = "glab api --hostname gitlab.com projects/acme%2Fapp/merge_requests?iids%5B%5D=4" + firstOne
	noneFive    = "glab api --hostname gitlab.com projects/acme%2Fapp/merge_requests?iids%5B%5D=5" + firstOne
	held        = `{"iid":4,"sha":"abc","diff_refs":{"base_sha":"b","head_sha":"abc","start_sha":"s"}}`
)

func writable() *double.Exec {
	exec := signedIn()
	exec.Ok(requestFour, held)
	exec.Ok(foundFour, "["+held+"]")
	exec.Ok(noneFive, "[]")
	exec.Ok(issueFour, "[]")
	exec.Ok(issueFive, `[{"iid":5}]`)
	exec.Ok("glab api --hostname gitlab.com projects/acme%2Fapp", `{"default_branch":"main"}`)
	for _, write := range [][2]string{
		{"POST", "projects/acme%2Fapp/merge_requests/4/notes"},
		{"POST", "projects/acme%2Fapp/issues/5/notes"},
		{"POST", "projects/acme%2Fapp/merge_requests/4/discussions"},
		{"POST", "projects/acme%2Fapp/merge_requests/4/approve"},
		{"POST", "projects/acme%2Fapp/issues"},
		{"POST", "projects/acme%2Fapp/merge_requests"},
		{"PUT", "projects/acme%2Fapp/merge_requests/4/merge"},
		{"PUT", "projects/acme%2Fapp/merge_requests/4"},
		{"PUT", "projects/acme%2Fapp/issues/5"},
	} {
		exec.Ok(writing(write[0], write[1]), `{"id":1,"iid":9,"web_url":"made","merge_commit_sha":"m"}`)
	}
	reviewReplies(exec)
	return exec
}

type writeCase struct {
	name string
	call func(forge port.Forge) error
	want []string
}

func (tc writeCase) run(t *testing.T) {
	exec := writable()
	expect.Equal(t, tc.call(forge(exec)), nil)
	expect.Equal(t, bodiesOf(exec), tc.want)
}

func reviewing(change request.Review) func(port.Forge) error {
	return func(forge port.Forge) error {
		_, err := forge.PostReview(change)
		return err
	}
}

func commenting(number int) func(port.Forge) error {
	return func(forge port.Forge) error {
		_, err := forge.PostComment(request.Change{Number: number, Text: "hi"})
		return err
	}
}

func TestEveryWriteSendsItsTextOnStandardInput(t *testing.T) {
	cases := []writeCase{
		{"comment on a merge request", commenting(4), []string{writing("POST", requestPath+"/notes") + ` {"body":"hi"}`}},
		{"comment on an issue", commenting(5), []string{writing("POST", "projects/acme%2Fapp/issues/5/notes") + ` {"body":"hi"}`}},
		{"approve", reviewing(request.Review{Number: 4, Commit: "abc", Verdict: "approve"}), []string{approve + ` {"sha":"abc"}`}},
		{"comment review with a remark", reviewing(request.Review{Number: 4, Commit: "abc", Verdict: "comment", Text: "see", Remarks: []request.Remark{{Path: "a", Line: 2, Text: "r"}}}), []string{
			drafting + ` {"note":"r","position":{"position_type":"text","base_sha":"b","head_sha":"abc","start_sha":"s","new_path":"a","old_path":"was","new_line":2,"old_line":2}}`,
			drafting + ` {"note":"see"}`,
			publish + ` {}`,
		}},
		{"request changes", reviewing(request.Review{Number: 4, Commit: "abc", Verdict: "request-changes", Text: "no"}), []string{
			drafting + ` {"note":"Changes requested.\n\nno"}`,
			publish + ` {}`,
		}},
		{"issue", func(forge port.Forge) error {
			_, err := forge.OpenIssue(request.Opening{Title: "-t", Text: "b", Labels: []string{"x", "y"}})
			return err
		}, []string{writing("POST", "projects/acme%2Fapp/issues") + ` {"title":"-t","description":"b","labels":"x,y"}`}},
		{"merge request", func(forge port.Forge) error {
			_, err := forge.OpenPullRequest(request.Opening{Title: "t", Branch: "f"})
			return err
		}, []string{writing("POST", "projects/acme%2Fapp/merge_requests") + ` {"title":"t","description":"","labels":"","source_branch":"f","target_branch":"main"}`}},
		{"merge", func(forge port.Forge) error {
			_, err := forge.Merge(request.Change{Number: 4, Commit: "abc"})
			return err
		}, []string{writing("PUT", "projects/acme%2Fapp/merge_requests/4/merge") + ` {"sha":"abc"}`}},
		{"labels", func(forge port.Forge) error {
			_, err := forge.SetLabels(request.Change{Number: 4, Labels: []string{"z"}})
			return err
		}, []string{writing("PUT", "projects/acme%2Fapp/merge_requests/4") + ` {"labels":"z"}`}},
		{"close", func(forge port.Forge) error {
			_, err := forge.CloseIssue(5)
			return err
		}, []string{writing("PUT", "projects/acme%2Fapp/issues/5") + ` {"state_event":"close"}`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type refusedCase struct {
	name string
	call func(forge port.Forge) error
	kind problem.ErrorKind
}

func (tc refusedCase) run(t *testing.T) {
	exec := writable()
	requireKind(t, tc.call(forge(exec)), tc.kind)
	expect.Equal(t, len(bodiesOf(exec)), 0)
}

func TestNothingIsWrittenWhenItMustNot(t *testing.T) {
	cases := []refusedCase{
		{"the commit moved before a review", reviewing(request.Review{Number: 4, Commit: "old", Verdict: "approve"}), problem.KindConflict},
		{"an unknown verdict", reviewing(request.Review{Number: 4, Commit: "abc", Verdict: "?"}), problem.KindInvalid},
		{"an empty comment review", reviewing(request.Review{Number: 4, Commit: "abc", Verdict: "comment"}), problem.KindInvalid},
		{"the commit moved before a merge", func(forge port.Forge) error {
			_, err := forge.Merge(request.Change{Number: 4, Commit: "old"})
			return err
		}, problem.KindConflict},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type whichCase struct {
	name   string
	change request.Change
	kind   problem.ErrorKind
	key    string
}

func (tc whichCase) run(t *testing.T) {
	exec := writable()
	exec.Ok(issueFour, `[{"iid":4}]`)
	exec.Ok(writing("POST", "projects/acme%2Fapp/issues/4/notes"), `{"id":1}`)
	exec.Ok(writing("PUT", "projects/acme%2Fapp/issues/4"), `{}`)
	_, err := forge(exec).PostComment(tc.change)
	if tc.kind != "" {
		requireKind(t, err, tc.kind)
		expect.Equal(t, len(bodiesOf(exec)), 0)
		return
	}
	expect.Equal(t, err, nil)
	expect.Equal(t, strings.HasPrefix(bodiesOf(exec)[0], tc.key), true)
}

func TestANumberThatBothHaveIsNeverGuessed(t *testing.T) {
	cases := []whichCase{
		{"not said", request.Change{Number: 4, Text: "t"}, problem.KindRefused, ""},
		{"the issue", request.Change{Number: 4, Text: "t", On: "issue"}, "", writing("POST", "projects/acme%2Fapp/issues/4/notes")},
		{"the merge request", request.Change{Number: 4, Text: "t", On: "pull-request"}, "", writing("POST", requestPath+"/notes")},
		{"neither", request.Change{Number: 5, Text: "t", On: "pull-request"}, problem.KindNotFound, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	expect.Equal(t, err, nil)
}

func requireNothingWritten(
	t *testing.T,
	exec *double.Exec,
) {
	t.Helper()
	expect.Equal(t, len(bodiesOf(exec)), 0)
}
