package github

import (
	"fmt"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/github/shape"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/internal/rest"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	stateOpen    = "open"
	stateClosed  = "closed"
	stateMerged  = "merged"
	stateAll     = "all"
	unknownState = "state must be open, closed, merged or all"
	newestFirst  = "sort=created&direction=desc"
	patchHeader  = "diff --git a/%s b/%s\n%s\n"
	noPatch      = "(no patch: a binary file, or one too large to show)"
	issueKind    = "c"
	reviewKind   = "r"
)

func stateOf(asked string) (
	sent string,
	err error,
) {
	switch asked {
	case "":
		return stateOpen, nil
	case stateOpen, stateClosed, stateAll:
		return asked, nil
	case stateMerged:
		return stateClosed, nil
	}
	return "", problem.Invalid(unknownState)
}

func (g *github) PullRequests(query request.Query) (
	list record.List[record.PullRequest],
	err error,
) {
	state, err := stateOf(query.State)
	if err != nil {
		return list, err
	}
	login, err := g.viewer()
	if err != nil {
		return list, err
	}
	found, complete, err := rest.Pages[shape.Pull](g.client, g.path("/pulls?state=%s&%s", state, newestFirst), rest.MostPages)
	if err != nil {
		return list, err
	}
	list = record.List[record.PullRequest]{Items: []record.PullRequest{}, Complete: complete}
	for _, pull := range found {
		if wanted(pull, query) {
			list.Items = append(list.Items, g.pullRecord(pull, login))
		}
	}
	return list, nil
}

func wanted(
	pull shape.Pull,
	query request.Query,
) bool {
	if query.State == stateMerged && pull.MergedAt == nil {
		return false
	}
	labels := labelsOf(pull.Issue)
	return !slices.ContainsFunc(query.Labels, func(label string) bool {
		return !slices.Contains(labels, label)
	})
}

func labelsOf(issue shape.Issue) (labels []string) {
	labels = []string{}
	for _, label := range issue.Labels {
		labels = append(labels, label.Name)
	}
	return labels
}

func (g *github) pullRecord(
	pull shape.Pull,
	login string,
) record.PullRequest {
	fork := pull.Head.Repo == nil || !strings.EqualFold(pull.Head.Repo.FullName, g.slug)
	return record.PullRequest{
		Number: pull.Number,
		Title:  pull.Title,
		Author: pull.User.Login,
		Mine:   pull.User.Login == login,
		Fork:   fork,
		Draft:  pull.Draft,
		Branch: pull.Head.Ref,
		Labels: labelsOf(pull.Issue),
		Commit: pull.Head.Sha,
		URL:    pull.HTMLURL,
	}
}

func (g *github) issues(query request.Query) (
	found []shape.Issue,
	complete bool,
	err error,
) {
	state, err := stateOf(query.State)
	if err != nil {
		return nil, false, err
	}
	asked := g.path("/issues?state=%s&%s", state, newestFirst)
	if len(query.Labels) > 0 {
		asked += "&labels=" + url.QueryEscape(strings.Join(query.Labels, ","))
	}
	return rest.Pages[shape.Issue](g.client, asked, rest.MostPages)
}

func (g *github) Issues(query request.Query) (
	list record.List[record.Issue],
	err error,
) {
	login, err := g.viewer()
	if err != nil {
		return list, err
	}
	found, complete, err := g.issues(query)
	if err != nil {
		return list, err
	}
	list = record.List[record.Issue]{Items: []record.Issue{}, Complete: complete}
	for _, issue := range found {
		if issue.PullRequest != nil {
			continue
		}
		list.Items = append(list.Items, record.Issue{
			Number: issue.Number,
			Title:  issue.Title,
			Author: issue.User.Login,
			Mine:   issue.User.Login == login,
			Labels: labelsOf(issue),
			URL:    issue.HTMLURL,
		})
	}
	return list, nil
}

func (g *github) Comments(query request.Query) (
	list record.List[record.Comment],
	err error,
) {
	login, err := g.viewer()
	if err != nil {
		return list, err
	}
	keep, complete, err := g.numbers(query)
	if err != nil {
		return list, err
	}
	list, err = g.comments(login, g.path("/issues/comments?%s", newestFirst), g.path("/pulls/comments?%s", newestFirst))
	if err != nil {
		return list, err
	}
	list.Complete = list.Complete && complete
	list.Items = slices.DeleteFunc(list.Items, func(comment record.Comment) bool {
		hidden := comment.Mine && !query.Mine
		return hidden || !keep(comment.Number)
	})
	return list, nil
}

func (g *github) numbers(query request.Query) (
	keep func(number int) bool,
	complete bool,
	err error,
) {
	if query.State == "" && len(query.Labels) == 0 {
		return func(int) bool { return true }, true, nil
	}
	found, complete, err := g.issues(query)
	if err != nil {
		return nil, false, err
	}
	held := map[int]bool{}
	for _, issue := range found {
		held[issue.Number] = true
	}
	return func(number int) bool { return held[number] }, complete, nil
}

func (g *github) comments(
	login string,
	onIssues string,
	onLines string,
) (
	list record.List[record.Comment],
	err error,
) {
	first, firstComplete, err := rest.Pages[shape.Comment](g.client, onIssues, rest.MostPages)
	if err != nil {
		return list, err
	}
	second, secondComplete, err := rest.Pages[shape.Comment](g.client, onLines, rest.MostPages)
	if err != nil {
		return list, err
	}
	list = record.List[record.Comment]{Items: []record.Comment{}, Complete: firstComplete && secondComplete}
	for _, comment := range first {
		list.Items = append(list.Items, commentRecord(issueKind, comment, login))
	}
	for _, comment := range second {
		list.Items = append(list.Items, commentRecord(reviewKind, comment, login))
	}
	return list, nil
}

func commentRecord(
	kind string,
	comment shape.Comment,
	login string,
) record.Comment {
	number, err := strconv.Atoi(path.Base(comment.IssueURL + comment.PullRequestURL))
	if err != nil {
		number = 0
	}
	on := record.OnIssue
	onPull := comment.PullRequestURL != "" || strings.Contains(comment.HTMLURL, "/pull/")
	if onPull {
		on = record.OnPullRequest
	}
	return record.Comment{
		ID:     kind + strconv.FormatInt(comment.ID, 10),
		Number: number,
		On:     on,
		Author: comment.User.Login,
		Mine:   comment.User.Login == login,
		Text:   comment.Body,
		URL:    comment.HTMLURL,
	}
}

func (g *github) pull(number int) (
	found shape.Pull,
	err error,
) {
	err = g.client.Get(g.path("/pulls/%d", number), &found)
	return found, err
}

func (g *github) PullRequest(number int) (
	found record.PullRequest,
	err error,
) {
	login, err := g.viewer()
	if err != nil {
		return found, err
	}
	pull, err := g.pull(number)
	if err != nil {
		return found, err
	}
	return g.pullRecord(pull, login), nil
}

func (g *github) Detail(number int) (
	detail record.Detail,
	err error,
) {
	login, err := g.viewer()
	if err != nil {
		return detail, err
	}
	pull, err := g.pull(number)
	if err != nil {
		return detail, err
	}
	said, err := g.comments(login, g.path("/issues/%d/comments", number), g.path("/pulls/%d/comments", number))
	if err != nil {
		return detail, err
	}
	files, complete, err := rest.Pages[shape.File](g.client, g.path("/pulls/%d/files", number), rest.MostPages)
	if err != nil {
		return detail, err
	}
	detail = record.Detail{
		PullRequest: g.pullRecord(pull, login),
		Text:        pull.Body,
		Comments:    said.Items,
		Files:       []record.File{},
		Complete:    said.Complete && complete,
	}
	for _, file := range files {
		detail.Files = append(detail.Files, record.File{Path: file.Filename, State: file.Status})
		detail.Patch += patchOf(file)
	}
	return detail, nil
}

func patchOf(file shape.File) string {
	shown := file.Patch
	if shown == "" {
		shown = noPatch
	}
	return fmt.Sprintf(patchHeader, file.Filename, file.Filename, shown)
}
