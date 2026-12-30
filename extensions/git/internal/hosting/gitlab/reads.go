package gitlab

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/gitlab/shape"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/internal/rest"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	stateOpen     = "open"
	stateOpened   = "opened"
	stateClosed   = "closed"
	stateMerged   = "merged"
	stateAll      = "all"
	noMergedIssue = "an issue is never merged: its state is open, closed or all"
	unknownState  = "state must be open, closed, merged or all"
	newestFirst   = "order_by=created_at&sort=desc"
	patchHeader   = "diff --git a/%s b/%s\n%s\n"
	noPatch       = "(no patch: a binary file, or one too large to show)"
	filterPages   = 50
	noteKind      = "n"
	onRequest     = "MergeRequest"
	onIssue       = "Issue"
	requestsPage  = "merge_requests"
	issuesPage    = "issues"
	noteAnchor    = "%s/-/%s/%d#note_%d"
)

func stateOf(asked string) (
	sent string,
	err error,
) {
	switch asked {
	case "", stateOpen:
		return stateOpened, nil
	case stateClosed, stateMerged, stateAll:
		return asked, nil
	}
	return "", problem.Invalid(unknownState)
}

func (g *gitlab) filtered(
	page string,
	state string,
	labels []string,
) string {
	terms := []string{newestFirst}
	if state != stateAll {
		terms = slices.Insert(terms, 0, "state="+state)
	}
	if len(labels) > 0 {
		terms = append(terms, "labels="+url.QueryEscape(strings.Join(labels, ",")))
	}
	return g.path("/%s?%s", page, strings.Join(terms, "&"))
}

func (g *gitlab) requests(query request.Query) (
	found []shape.Request,
	complete bool,
	err error,
) {
	state, err := stateOf(query.State)
	if err != nil {
		return nil, false, err
	}
	return rest.Pages[shape.Request](g.client, g.filtered(requestsPage, state, query.Labels), rest.MostPages)
}

func (g *gitlab) issues(query request.Query) (
	found []shape.Issue,
	complete bool,
	err error,
) {
	state, err := stateOf(query.State)
	if err != nil {
		return nil, false, err
	}
	if state == stateMerged {
		return nil, false, problem.Invalid(noMergedIssue)
	}
	return rest.Pages[shape.Issue](g.client, g.filtered(issuesPage, state, query.Labels), rest.MostPages)
}

func labelsOf(labels []string) []string {
	if labels == nil {
		return []string{}
	}
	return labels
}

func requestRecord(
	found shape.Request,
	login string,
) record.PullRequest {
	return record.PullRequest{
		Number: found.IID,
		Title:  found.Title,
		Author: found.Author.Username,
		Mine:   found.Author.Username == login,
		Fork:   found.SourceProjectID != found.TargetProjectID,
		Draft:  found.Draft,
		Branch: found.SourceBranch,
		Labels: labelsOf(found.Labels),
		Commit: found.Sha,
		URL:    found.WebURL,
	}
}

func (g *gitlab) PullRequests(query request.Query) (
	list record.List[record.PullRequest],
	err error,
) {
	login, err := g.viewer()
	if err != nil {
		return list, err
	}
	found, complete, err := g.requests(query)
	if err != nil {
		return list, err
	}
	list = record.List[record.PullRequest]{Items: []record.PullRequest{}, Complete: complete}
	for _, item := range found {
		list.Items = append(list.Items, requestRecord(item, login))
	}
	return list, nil
}

func (g *gitlab) Issues(query request.Query) (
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
	for _, item := range found {
		list.Items = append(list.Items, record.Issue{
			Number: item.IID,
			Title:  item.Title,
			Author: item.Author.Username,
			Mine:   item.Author.Username == login,
			Labels: labelsOf(item.Labels),
			URL:    item.WebURL,
		})
	}
	return list, nil
}

func (g *gitlab) details() (
	project shape.Project,
	err error,
) {
	err = g.client.Get(g.project, &project)
	return project, err
}

func commentRecord(
	note shape.Note,
	project string,
	login string,
) record.Comment {
	page, on := issuesPage, record.OnIssue
	if note.NoteableType == onRequest {
		page, on = requestsPage, record.OnPullRequest
	}
	return record.Comment{
		ID:     noteKind + strconv.FormatInt(note.ID, 10),
		Number: note.NoteableIID,
		On:     on,
		Author: note.Author.Username,
		Mine:   note.Author.Username == login,
		Text:   note.Body,
		URL:    fmt.Sprintf(noteAnchor, project, page, note.NoteableIID, note.ID),
	}
}

func (g *gitlab) Comments(query request.Query) (
	list record.List[record.Comment],
	err error,
) {
	login, err := g.viewer()
	if err != nil {
		return list, err
	}
	keep, complete, err := g.targets(query)
	if err != nil {
		return list, err
	}
	project, err := g.details()
	if err != nil {
		return list, err
	}
	events, all, err := rest.Pages[shape.Event](g.client, g.path("/events?action=commented&target_type=note&sort=desc"), rawPages(query))
	if err != nil {
		return list, err
	}
	list = record.List[record.Comment]{Items: []record.Comment{}, Complete: all && complete}
	for _, event := range events {
		if shown(event.Note, login, query, keep) {
			list.Items = append(list.Items, commentRecord(*event.Note, project.WebURL, login))
		}
	}
	return list, nil
}

func shown(
	note *shape.Note,
	login string,
	query request.Query,
	keep func(note shape.Note) bool,
) bool {
	if note == nil || note.System {
		return false
	}
	discussed := note.NoteableType == onRequest || note.NoteableType == onIssue
	if !discussed {
		return false
	}
	hidden := note.Author.Username == login && !query.Mine
	return !hidden && keep(*note)
}

func rawPages(query request.Query) int {
	if query.State == "" && len(query.Labels) == 0 {
		return rest.MostPages
	}
	return filterPages
}

func (g *gitlab) targets(query request.Query) (
	keep func(note shape.Note) bool,
	complete bool,
	err error,
) {
	if query.State == "" && len(query.Labels) == 0 {
		return func(shape.Note) bool { return true }, true, nil
	}
	requests, requestsAll, err := g.requests(query)
	if err != nil {
		return nil, false, err
	}
	issues, issuesAll, err := g.issuesDiscussed(query)
	if err != nil {
		return nil, false, err
	}
	held := map[string]bool{}
	for _, item := range requests {
		held[onRequest+strconv.Itoa(item.IID)] = true
	}
	for _, item := range issues {
		held[onIssue+strconv.Itoa(item.IID)] = true
	}
	keep = func(note shape.Note) bool { return held[note.NoteableType+strconv.Itoa(note.NoteableIID)] }
	return keep, requestsAll && issuesAll, nil
}

func (g *gitlab) issuesDiscussed(query request.Query) (
	found []shape.Issue,
	complete bool,
	err error,
) {
	if query.State == stateMerged {
		return nil, true, nil
	}
	return g.issues(query)
}

func (g *gitlab) request(number int) (
	found shape.Request,
	err error,
) {
	err = g.client.Get(g.path("/merge_requests/%d", number), &found)
	return found, err
}

func (g *gitlab) PullRequest(number int) (
	found record.PullRequest,
	err error,
) {
	login, err := g.viewer()
	if err != nil {
		return found, err
	}
	item, err := g.request(number)
	if err != nil {
		return found, err
	}
	return requestRecord(item, login), nil
}

func (g *gitlab) Detail(number int) (
	detail record.Detail,
	err error,
) {
	login, err := g.viewer()
	if err != nil {
		return detail, err
	}
	item, err := g.request(number)
	if err != nil {
		return detail, err
	}
	said, saidAll, err := g.notes(number, login)
	if err != nil {
		return detail, err
	}
	diffs, diffsAll, err := rest.Pages[shape.Diff](g.client, g.path("/merge_requests/%d/diffs", number), rest.MostPages)
	if err != nil {
		return detail, err
	}
	detail = record.Detail{
		PullRequest: requestRecord(item, login),
		Text:        item.Description,
		Comments:    said,
		Files:       []record.File{},
		Complete:    saidAll && diffsAll,
	}
	for _, file := range diffs {
		detail.Files = append(detail.Files, record.File{Path: file.NewPath, State: stateOfFile(file)})
		detail.Patch += patchOf(file)
	}
	return detail, nil
}

func (g *gitlab) notes(
	number int,
	login string,
) (
	comments []record.Comment,
	complete bool,
	err error,
) {
	project, err := g.details()
	if err != nil {
		return nil, false, err
	}
	notes, complete, err := rest.Pages[shape.Note](g.client, g.path("/merge_requests/%d/notes?sort=asc", number), rest.MostPages)
	if err != nil {
		return nil, false, err
	}
	comments = []record.Comment{}
	for _, note := range notes {
		if note.System {
			continue
		}
		note.NoteableType, note.NoteableIID = onRequest, number
		comments = append(comments, commentRecord(note, project.WebURL, login))
	}
	return comments, complete, nil
}

func stateOfFile(file shape.Diff) string {
	switch {
	case file.NewFile:
		return "added"
	case file.DeletedFile:
		return "removed"
	case file.RenamedFile:
		return "renamed"
	}
	return "modified"
}

func patchOf(file shape.Diff) string {
	shown := strings.TrimSuffix(file.Diff, "\n")
	if shown == "" {
		shown = noPatch
	}
	return fmt.Sprintf(patchHeader, file.NewPath, file.NewPath, shown)
}
