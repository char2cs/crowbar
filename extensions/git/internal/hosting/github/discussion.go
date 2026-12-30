package github

import (
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/github/graph"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/github/shape"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/internal/rest"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
)

const (
	issueKind    = "c"
	lineKind     = "r"
	reviewKind   = "v"
	pendingState = "PENDING"
	filterPages  = 50
	graphPath    = "graphql"
	reviewsQuery = "query($owner:String!,$name:String!,$states:[PullRequestState!],$after:String){repository(owner:$owner,name:$name){" +
		"pullRequests(first:100,after:$after,states:$states,orderBy:{field:UPDATED_AT,direction:DESC}){pageInfo{hasNextPage endCursor}" +
		"nodes{number reviews(first:100){pageInfo{hasNextPage}nodes{databaseId body state url author{login}}}}}}}"
)

func rawPages(query request.Query) int {
	if query.State == "" && len(query.Labels) == 0 {
		return rest.MostPages
	}
	return filterPages
}

func merged(issue shape.Issue) bool {
	return issue.PullRequest != nil && issue.PullRequest.MergedAt != nil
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
	list, err = g.comments(login, g.path("/issues/comments?%s", newestFirst), g.path("/pulls/comments?%s", newestFirst), rawPages(query))
	if err != nil {
		return list, err
	}
	reviews, reviewed, err := g.reviewsOf(query.State, login)
	if err != nil {
		return list, err
	}
	list.Complete = list.Complete && complete && reviewed
	list.Items = slices.DeleteFunc(append(list.Items, reviews...), func(comment record.Comment) bool {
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
		held[issue.Number] = query.State != stateMerged || merged(issue)
	}
	return func(number int) bool { return held[number] }, complete, nil
}

func (g *github) comments(
	login string,
	onIssues string,
	onLines string,
	most int,
) (
	list record.List[record.Comment],
	err error,
) {
	first, firstComplete, err := rest.Pages[shape.Comment](g.client, onIssues, most)
	if err != nil {
		return list, err
	}
	second, secondComplete, err := rest.Pages[shape.Comment](g.client, onLines, most)
	if err != nil {
		return list, err
	}
	list = record.List[record.Comment]{Items: []record.Comment{}, Complete: firstComplete && secondComplete}
	for _, comment := range first {
		list.Items = append(list.Items, commentRecord(issueKind, comment, login))
	}
	for _, comment := range second {
		list.Items = append(list.Items, commentRecord(lineKind, comment, login))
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

func appendReview(
	texts []record.Comment,
	review shape.Comment,
	number int,
	login string,
) []record.Comment {
	unwritten := review.Body == "" || review.State == pendingState
	if unwritten {
		return texts
	}
	said := commentRecord(reviewKind, review, login)
	said.Number, said.On = number, record.OnPullRequest
	return append(texts, said)
}

func (g *github) reviewTexts(
	number int,
	login string,
) (
	texts []record.Comment,
	complete bool,
	err error,
) {
	reviews, complete, err := rest.Pages[shape.Comment](g.client, g.path("/pulls/%d/reviews", number), rest.MostPages)
	if err != nil {
		return nil, false, err
	}
	for _, review := range reviews {
		texts = appendReview(texts, review, number, login)
	}
	return texts, complete, nil
}

func statesOf(asked string) []string {
	switch asked {
	case stateOpen:
		return []string{"OPEN"}
	case stateClosed:
		return []string{"CLOSED", "MERGED"}
	case stateMerged:
		return []string{"MERGED"}
	}
	return nil
}

func (g *github) reviewsOf(
	state string,
	login string,
) (
	texts []record.Comment,
	complete bool,
	err error,
) {
	owner, name, _ := strings.Cut(g.slug, "/")
	question := graph.Question{Query: reviewsQuery}
	question.Variables.Owner, question.Variables.Name, question.Variables.States = owner, name, statesOf(state)
	for range rest.MostPages {
		answer := graph.Answer{}
		if err = g.client.Send(methodPost, graphPath, question, &answer); err != nil {
			return nil, false, err
		}
		page := answer.Data.Repository.PullRequests
		found, whole := pageTexts(answer, login)
		texts = append(texts, found...)
		ended := !whole || !page.PageInfo.HasNextPage
		if ended {
			return texts, whole, nil
		}
		question.Variables.After = &page.PageInfo.EndCursor
	}
	return texts, false, nil
}

func pageTexts(
	answer graph.Answer,
	login string,
) (
	texts []record.Comment,
	whole bool,
) {
	whole = true
	for _, pull := range answer.Data.Repository.PullRequests.Nodes {
		whole = whole && !pull.Reviews.PageInfo.HasNextPage
		for _, node := range pull.Reviews.Nodes {
			review := shape.Comment{ID: node.DatabaseID, Body: node.Body, State: node.State, HTMLURL: node.URL}
			review.User.Login = node.Author.Login
			texts = appendReview(texts, review, pull.Number, login)
		}
	}
	return texts, whole
}
