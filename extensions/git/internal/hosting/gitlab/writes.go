package gitlab

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/gitlab/shape"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/internal/rest"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	methodPost = "POST"
	methodPut  = "PUT"

	movedReason  = "Someone pushed to merge request !%d since it was read. Read it again."
	absentReason = "there is no issue or merge request %d of that kind here"
	bothReason   = "%d is both an issue and a merge request here. Say which with `on`."
)

func (g *gitlab) has(
	page string,
	number int,
) (
	found bool,
	err error,
) {
	matching, _, err := rest.Pages[shape.Issue](g.client, g.path("/%s?iids%%5B%%5D=%d", page, number), 1)
	return len(matching) > 0, err
}

func (g *gitlab) target(
	number int,
	asked string,
) (
	page string,
	err error,
) {
	pages, err := g.pagesOf(number)
	if err != nil {
		return "", err
	}
	if asked == record.OnIssue {
		pages = slices.DeleteFunc(pages, func(held string) bool { return held != issuesPage })
	}
	if asked == record.OnPullRequest {
		pages = slices.DeleteFunc(pages, func(held string) bool { return held != requestsPage })
	}
	switch len(pages) {
	case 0:
		return "", problem.Error{Kind: problem.KindNotFound, Message: fmt.Sprintf(absentReason, number)}
	case 1:
		return pages[0], nil
	}
	return "", problem.Refused(fmt.Sprintf(bothReason, number))
}

func (g *gitlab) pagesOf(number int) (
	pages []string,
	err error,
) {
	for _, page := range []string{requestsPage, issuesPage} {
		found, err := g.has(page, number)
		if err != nil {
			return nil, err
		}
		if found {
			pages = append(pages, page)
		}
	}
	return pages, nil
}

func (g *gitlab) say(
	page string,
	number int,
	text string,
) (
	made shape.Note,
	err error,
) {
	body := struct {
		Body string `json:"body"`
	}{text}
	err = g.client.Send(methodPost, g.path("/%s/%d/notes", page, number), body, &made)
	return made, err
}

func (g *gitlab) PostComment(change request.Change) (
	comment record.Comment,
	err error,
) {
	page, err := g.target(change.Number, change.On)
	if err != nil {
		return comment, err
	}
	made, err := g.say(page, change.Number, change.Text)
	if err != nil {
		return comment, err
	}
	login, err := g.viewer()
	if err != nil {
		return comment, err
	}
	project, err := g.details()
	if err != nil {
		return comment, err
	}
	made.NoteableIID, made.Body, made.Author.Username = change.Number, change.Text, login
	if page == requestsPage {
		made.NoteableType = onRequest
	}
	return commentRecord(made, project.WebURL, login), nil
}

func (g *gitlab) unmoved(
	number int,
	commit string,
) (
	found shape.Request,
	err error,
) {
	found, err = g.request(number)
	if err != nil {
		return found, err
	}
	if found.Sha != commit {
		return found, problem.Conflict(fmt.Sprintf(movedReason, number))
	}
	return found, nil
}

func (g *gitlab) OpenIssue(opening request.Opening) (
	posted record.Posted,
	err error,
) {
	body := struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Labels      string `json:"labels"`
	}{opening.Title, opening.Text, strings.Join(opening.Labels, ",")}
	return g.open(g.path("/issues"), body)
}

func (g *gitlab) open(
	at string,
	body any,
) (
	posted record.Posted,
	err error,
) {
	made := shape.Issue{}
	if err = g.client.Send(methodPost, at, body, &made); err != nil {
		return posted, err
	}
	return record.Posted{Number: made.IID, URL: made.WebURL}, nil
}

func (g *gitlab) OpenPullRequest(opening request.Opening) (
	posted record.Posted,
	err error,
) {
	project, err := g.details()
	if err != nil {
		return posted, err
	}
	body := struct {
		Title        string `json:"title"`
		Description  string `json:"description"`
		Labels       string `json:"labels"`
		SourceBranch string `json:"source_branch"`
		TargetBranch string `json:"target_branch"`
	}{opening.Title, opening.Text, strings.Join(opening.Labels, ","), opening.Branch, project.DefaultBranch}
	return g.open(g.path("/merge_requests"), body)
}

func (g *gitlab) Merge(change request.Change) (
	posted record.Posted,
	err error,
) {
	if _, err = g.unmoved(change.Number, change.Commit); err != nil {
		return posted, err
	}
	body := struct {
		Sha string `json:"sha"`
	}{change.Commit}
	made := struct {
		Sha string `json:"merge_commit_sha"`
	}{}
	if err = g.client.Send(methodPut, g.path("/merge_requests/%d/merge", change.Number), body, &made); err != nil {
		return posted, err
	}
	return record.Posted{Number: change.Number, Commit: cmp.Or(made.Sha, change.Commit)}, nil
}

func (g *gitlab) SetLabels(change request.Change) (
	posted record.Posted,
	err error,
) {
	page, err := g.target(change.Number, change.On)
	if err != nil {
		return posted, err
	}
	body := struct {
		Labels string `json:"labels"`
	}{strings.Join(change.Labels, ",")}
	var made any
	if err = g.client.Send(methodPut, g.path("/%s/%d", page, change.Number), body, &made); err != nil {
		return posted, err
	}
	return record.Posted{Number: change.Number, Labels: labelsOf(change.Labels)}, nil
}

func (g *gitlab) CloseIssue(number int) (
	posted record.Posted,
	err error,
) {
	body := struct {
		Event string `json:"state_event"`
	}{"close"}
	made := shape.Issue{}
	if err = g.client.Send(methodPut, g.path("/issues/%d", number), body, &made); err != nil {
		return posted, err
	}
	return record.Posted{Number: number, URL: made.WebURL}, nil
}
