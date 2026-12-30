package github_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/port"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	pullTwo = "gh api --hostname github.com repos/acme/api/pulls/2"
	byEve   = `{"number":2,"user":{"login":"eve"},"head":{"sha":"abc"}}`
	byMe    = `{"number":2,"user":{"login":"me"},"head":{"sha":"abc"}}`
)

type reviewCase struct {
	name    string
	pull    string
	review  request.Review
	body    string
	verdict string
}

func (tc reviewCase) run(t *testing.T) {
	key := writing("POST", "repos/acme/api/pulls/2/reviews")
	exec := signedIn()
	exec.Ok(pullTwo, tc.pull)
	exec.Ok(key, `{"html_url":"rv"}`)
	posted, err := forge(exec).PostReview(tc.review)
	expect.Equal(t, err, nil)
	expect.Equal(t, posted.Verdict, tc.verdict)
	expect.Equal(t, bodyOf(exec, key), tc.body)
}

func TestAReviewIsPostedAtTheCommitThatWasRead(t *testing.T) {
	remarks := []request.Remark{{Path: "a.go", Line: 3, Text: "here"}}
	cases := []reviewCase{
		{
			"approve another's", byEve,
			request.Review{Number: 2, Commit: "abc", Verdict: "approve"},
			`{"commit_id":"abc","event":"APPROVE","body":"","comments":[]}`, "approve",
		},
		{
			"my own becomes a comment", byMe,
			request.Review{Number: 2, Commit: "abc", Verdict: "approve"},
			`{"commit_id":"abc","event":"COMMENT","body":"Approved.","comments":[]}`, "comment",
		},
		{
			"changes with remarks", byEve,
			request.Review{Number: 2, Commit: "abc", Verdict: "request-changes", Text: "no", Remarks: remarks},
			`{"commit_id":"abc","event":"REQUEST_CHANGES","body":"no","comments":[{"path":"a.go","line":3,"side":"RIGHT","body":"here"}]}`, "request-changes",
		},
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
	exec := signedIn()
	exec.Ok(pullTwo, byEve)
	exec.Ok("gh api --hostname github.com repos/acme/api/issues/2", `{"number":2,"pull_request":{}}`)
	requireKind(t, tc.call(forge(exec)), tc.kind)
	expect.Equal(t, len(written(exec)), 0)
}

func written(exec *double.Exec) (bodies []string) {
	for _, call := range exec.Calls {
		if len(call.Stdin) > 0 {
			bodies = append(bodies, string(call.Stdin))
		}
	}
	return bodies
}

func review(change request.Review) func(port.Forge) error {
	return func(forge port.Forge) error {
		_, err := forge.PostReview(change)
		return err
	}
}

func TestNothingIsWrittenWhenItMustNot(t *testing.T) {
	cases := []refusedCase{
		{"the commit moved before a review", review(request.Review{Number: 2, Commit: "old", Verdict: "approve"}), problem.KindConflict},
		{"an unknown verdict", review(request.Review{Number: 2, Commit: "abc", Verdict: "yes"}), problem.KindInvalid},
		{"an empty comment review", review(request.Review{Number: 2, Commit: "abc", Verdict: "comment"}), problem.KindInvalid},
		{"the commit moved before a merge", func(forge port.Forge) error {
			_, err := forge.Merge(request.Change{Number: 2, Commit: "old"})
			return err
		}, problem.KindConflict},
		{"closing a pull request as an issue", func(forge port.Forge) error {
			_, err := forge.CloseIssue(2)
			return err
		}, problem.KindRefused},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type postCase struct {
	name string
	key  string
	body string
	call func(forge port.Forge) error
}

func (tc postCase) run(t *testing.T) {
	exec := signedIn()
	exec.Ok(pullTwo, byEve)
	exec.Ok("gh api --hostname github.com repos/acme/api", `{"default_branch":"main"}`)
	exec.Ok("gh api --hostname github.com repos/acme/api/issues/2", `{"number":2}`)
	exec.Ok(tc.key, `{"number":9,"html_url":"made","sha":"merged","id":4}`)
	expect.Equal(t, tc.call(forge(exec)), nil)
	expect.Equal(t, bodyOf(exec, tc.key), tc.body)
}

func TestEveryWriteSendsItsTextOnStandardInput(t *testing.T) {
	cases := []postCase{
		{"comment", writing("POST", "repos/acme/api/issues/2/comments"), `{"body":"-F x"}`, func(forge port.Forge) error {
			_, err := forge.PostComment(request.Change{Number: 2, Text: "-F x"})
			return err
		}},
		{"issue", writing("POST", "repos/acme/api/issues"), `{"title":"--t","body":"b","labels":["l"]}`, func(forge port.Forge) error {
			_, err := forge.OpenIssue(request.Opening{Title: "--t", Text: "b", Labels: []string{"l"}})
			return err
		}},
		{"pull request", writing("POST", "repos/acme/api/pulls"), `{"title":"t","body":"","head":"-b","base":"main"}`, func(forge port.Forge) error {
			_, err := forge.OpenPullRequest(request.Opening{Title: "t", Branch: "-b"})
			return err
		}},
		{"merge", writing("PUT", "repos/acme/api/pulls/2/merge"), `{"sha":"abc"}`, func(forge port.Forge) error {
			_, err := forge.Merge(request.Change{Number: 2, Commit: "abc"})
			return err
		}},
		{"labels", writing("PUT", "repos/acme/api/issues/2/labels"), `{"labels":[]}`, func(forge port.Forge) error {
			_, err := forge.SetLabels(request.Change{Number: 2})
			return err
		}},
		{"close", writing("PATCH", "repos/acme/api/issues/2"), `{"state":"closed"}`, func(forge port.Forge) error {
			_, err := forge.CloseIssue(2)
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAPullRequestCanBeOpenedWithLabels(t *testing.T) {
	exec := signedIn()
	exec.Ok("gh api --hostname github.com repos/acme/api", `{"default_branch":"main"}`)
	exec.Ok(writing("POST", "repos/acme/api/pulls"), `{"number":9,"html_url":"made"}`)
	exec.Ok(writing("PUT", "repos/acme/api/issues/9/labels"), `[]`)
	posted, err := forge(exec).OpenPullRequest(request.Opening{Title: "t", Branch: "b", Labels: []string{"l"}})
	expect.Equal(t, err, nil)
	expect.Equal(t, posted.Number, 9)
	expect.Equal(t, bodyOf(exec, writing("PUT", "repos/acme/api/issues/9/labels")), `{"labels":["l"]}`)
}

type onCase struct {
	name  string
	found string
	on    string
	kind  problem.ErrorKind
}

func (tc onCase) run(t *testing.T) {
	exec := signedIn()
	exec.Ok("gh api --hostname github.com repos/acme/api/issues/2", tc.found)
	_, commentErr := forge(exec).PostComment(request.Change{Number: 2, Text: "t", On: tc.on})
	requireKind(t, commentErr, tc.kind)
	_, labelErr := forge(exec).SetLabels(request.Change{Number: 2, On: tc.on})
	requireKind(t, labelErr, tc.kind)
	expect.Equal(t, len(written(exec)), 0)
}

func TestAWrongOnIsRefused(t *testing.T) {
	cases := []onCase{
		{"an issue asked for as a pull request", `{"number":2}`, "pull-request", problem.KindRefused},
		{"a pull request asked for as an issue", `{"number":2,"pull_request":{}}`, "issue", problem.KindRefused},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAPullRequestWhoseLabelsFailIsStillGivenBack(t *testing.T) {
	exec := signedIn()
	exec.Ok("gh api --hostname github.com repos/acme/api", `{"default_branch":"main"}`)
	exec.Ok(writing("POST", "repos/acme/api/pulls"), `{"number":9,"html_url":"made"}`)
	exec.Exit(writing("PUT", "repos/acme/api/issues/9/labels"), "gh: Validation Failed (HTTP 422)")
	posted, err := forge(exec).OpenPullRequest(request.Opening{Title: "t", Branch: "b", Labels: []string{"l"}})
	expect.Equal(t, err, nil)
	expect.Equal(t, posted.Number, 9)
	expect.Equal(t, posted.Note, "The pull request is open, but its labels l could not be set: Validation Failed (HTTP 422)")
}
