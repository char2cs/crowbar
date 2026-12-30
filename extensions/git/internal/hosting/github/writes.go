package github

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/github/sent"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/github/shape"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	methodPost  = "POST"
	methodPut   = "PUT"
	methodPatch = "PATCH"

	verdictApprove = "approve"
	verdictComment = "comment"
	verdictChanges = "request-changes"
	rightSide      = "RIGHT"
	eventApprove   = "APPROVE"
	eventChanges   = "REQUEST_CHANGES"
	eventComment   = "COMMENT"

	movedReason    = "Someone pushed to pull request #%d since it was read. Read it again."
	verdictReason  = "verdict must be approve, comment or request-changes"
	emptyReason    = "a comment review needs text or remarks"
	unlabelledNote = "The pull request is open, but its labels %s could not be set: %s"
	notIssueReason = "#%d is a pull request, not an issue"
	otherReason    = "#%d is the %s, there is no %s of that number"
)

func (g *github) PostComment(change request.Change) (
	comment record.Comment,
	err error,
) {
	if err = g.is(change.Number, change.On); err != nil {
		return comment, err
	}
	made := shape.Comment{}
	body := struct {
		Body string `json:"body"`
	}{change.Text}
	if err = g.client.Send(methodPost, g.path("/issues/%d/comments", change.Number), body, &made); err != nil {
		return comment, err
	}
	comment = commentRecord(issueKind, made, made.User.Login)
	comment.Number, comment.Text = change.Number, change.Text
	return comment, nil
}

func (g *github) unmoved(
	number int,
	commit string,
) (
	pull shape.Pull,
	err error,
) {
	pull, err = g.pull(number)
	if err != nil {
		return pull, err
	}
	if pull.Head.Sha != commit {
		return pull, problem.Conflict(fmt.Sprintf(movedReason, number))
	}
	return pull, nil
}

func eventOf(verdict string) (
	event string,
	stands string,
	err error,
) {
	switch verdict {
	case verdictApprove:
		return eventApprove, "Approved.", nil
	case verdictChanges:
		return eventChanges, "Changes requested.", nil
	case verdictComment:
		return eventComment, "", nil
	}
	return "", "", problem.Invalid(verdictReason)
}

func (g *github) PostReview(asked request.Review) (
	result record.Posted,
	err error,
) {
	body, verdict, err := g.reviewOf(asked)
	if err != nil {
		return result, err
	}
	made := shape.Posted{}
	if err = g.client.Send(methodPost, g.path("/pulls/%d/reviews", asked.Number), body, &made); err != nil {
		return result, err
	}
	return record.Posted{Number: asked.Number, URL: made.HTMLURL, Commit: asked.Commit, Verdict: verdict}, nil
}

func (g *github) reviewOf(asked request.Review) (
	body sent.Review,
	verdict string,
	err error,
) {
	event, stands, err := eventOf(asked.Verdict)
	if err != nil {
		return body, "", err
	}
	pull, err := g.unmoved(asked.Number, asked.Commit)
	if err != nil {
		return body, "", err
	}
	login, err := g.viewer()
	if err != nil {
		return body, "", err
	}
	body = sent.Review{CommitID: asked.Commit, Event: event, Body: asked.Text, Comments: []sent.Remark{}}
	for _, line := range asked.Remarks {
		body.Comments = append(body.Comments, sent.Remark{Path: line.Path, Line: line.Line, Side: rightSide, Body: line.Text})
	}
	verdict = asked.Verdict
	if pull.User.Login == login {
		body.Event, verdict = eventComment, verdictComment
		body.Body = cmp.Or(body.Body, stands)
	}
	return finished(body, stands, verdict)
}

func finished(
	body sent.Review,
	stands string,
	verdict string,
) (
	ready sent.Review,
	posting string,
	err error,
) {
	if body.Event != eventApprove {
		body.Body = cmp.Or(body.Body, stands)
	}
	silent := body.Body == "" && len(body.Comments) == 0
	if silent && body.Event == eventComment {
		return body, "", problem.Invalid(emptyReason)
	}
	return body, verdict, nil
}

func (g *github) OpenIssue(opening request.Opening) (
	result record.Posted,
	err error,
) {
	body := struct {
		Title  string   `json:"title"`
		Body   string   `json:"body"`
		Labels []string `json:"labels"`
	}{opening.Title, opening.Text, listed(opening.Labels)}
	made := shape.Posted{}
	if err = g.client.Send(methodPost, g.path("/issues"), body, &made); err != nil {
		return result, err
	}
	return record.Posted{Number: made.Number, URL: made.HTMLURL}, nil
}

func listed(labels []string) []string {
	if labels == nil {
		return []string{}
	}
	return labels
}

func (g *github) OpenPullRequest(opening request.Opening) (
	result record.Posted,
	err error,
) {
	repository := shape.Repository{}
	if err = g.client.Get(g.path(""), &repository); err != nil {
		return result, err
	}
	body := struct {
		Title string `json:"title"`
		Body  string `json:"body"`
		Head  string `json:"head"`
		Base  string `json:"base"`
	}{opening.Title, opening.Text, opening.Branch, repository.DefaultBranch}
	made := shape.Posted{}
	if err = g.client.Send(methodPost, g.path("/pulls"), body, &made); err != nil {
		return result, err
	}
	result = record.Posted{Number: made.Number, URL: made.HTMLURL}
	if len(opening.Labels) == 0 {
		return result, nil
	}
	if _, unlabelled := g.SetLabels(request.Change{Number: made.Number, Labels: opening.Labels}); unlabelled != nil {
		result.Note = fmt.Sprintf(unlabelledNote, strings.Join(opening.Labels, ", "), problem.AsError(unlabelled).Message)
	}
	return result, nil
}

func (g *github) Merge(change request.Change) (
	result record.Posted,
	err error,
) {
	if _, err = g.unmoved(change.Number, change.Commit); err != nil {
		return result, err
	}
	body := struct {
		Sha string `json:"sha"`
	}{change.Commit}
	made := shape.Posted{}
	if err = g.client.Send(methodPut, g.path("/pulls/%d/merge", change.Number), body, &made); err != nil {
		return result, err
	}
	return record.Posted{Number: change.Number, Commit: made.Sha}, nil
}

func (g *github) SetLabels(change request.Change) (
	result record.Posted,
	err error,
) {
	if err = g.is(change.Number, change.On); err != nil {
		return result, err
	}
	body := struct {
		Labels []string `json:"labels"`
	}{listed(change.Labels)}
	var made any
	if err = g.client.Send(methodPut, g.path("/issues/%d/labels", change.Number), body, &made); err != nil {
		return result, err
	}
	return record.Posted{Number: change.Number, Labels: body.Labels}, nil
}

func (g *github) CloseIssue(number int) (
	result record.Posted,
	err error,
) {
	found := shape.Issue{}
	if err = g.client.Get(g.path("/issues/%d", number), &found); err != nil {
		return result, err
	}
	if found.PullRequest != nil {
		return result, problem.Refused(fmt.Sprintf(notIssueReason, number))
	}
	body := struct {
		State string `json:"state"`
	}{stateClosed}
	made := shape.Posted{}
	if err = g.client.Send(methodPatch, g.path("/issues/%d", number), body, &made); err != nil {
		return result, err
	}
	return record.Posted{Number: number, URL: made.HTMLURL}, nil
}

func (g *github) is(
	number int,
	asked string,
) error {
	if asked == "" {
		return nil
	}
	found := shape.Issue{}
	if err := g.client.Get(g.path("/issues/%d", number), &found); err != nil {
		return err
	}
	actual := record.OnIssue
	if found.PullRequest != nil {
		actual = record.OnPullRequest
	}
	if actual != asked {
		return problem.Refused(fmt.Sprintf(otherReason, number, actual, asked))
	}
	return nil
}
