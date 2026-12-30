package hosting

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
	"github.com/char2cs/crowbar/extensions/guest/problem"
	"github.com/char2cs/crowbar/extensions/guest/route"
)

const (
	noText        = "a comment needs text"
	noCommit      = "give the commit that was read, so that a newer one is not judged unseen"
	noTitle       = "give a title"
	noBranch      = "give the branch to merge from"
	brokenRemarks = "every remark needs a path, a line and text"
	unknownOn     = "on must be pull-request or issue"
)

func (h *hosting) writes(named map[string]route.ServeFunc) {
	named["post-comment"] = answering(h.comment)
	named["post-review"] = answering(h.review)
	named["open-issue"] = answering(h.openIssue)
	named["open-pull-request"] = answering(h.openPullRequest)
	named["merge-pull-request"] = answering(h.merge)
	named["set-labels"] = answering(h.label)
	named["close-issue"] = answering(h.close)
}

func (h *hosting) comment(
	space string,
	asked request.Change,
) (
	comment record.Comment,
	err error,
) {
	if asked.Text == "" {
		return comment, problem.Invalid(noText)
	}
	if !known(asked.On) {
		return comment, problem.Invalid(unknownOn)
	}
	forge, err := h.numbered(space, asked.Repository, asked.Number)
	if err != nil {
		return comment, err
	}
	return forge.PostComment(asked)
}

func known(on string) bool {
	return slices.Contains([]string{"", record.OnPullRequest, record.OnIssue}, on)
}

func incomplete(remark request.Remark) bool {
	if remark.Line <= 0 {
		return true
	}
	return remark.Path == "" || remark.Text == ""
}

func (h *hosting) review(
	space string,
	asked request.Review,
) (
	posted record.Posted,
	err error,
) {
	if asked.Commit == "" {
		return posted, problem.Invalid(noCommit)
	}
	if slices.ContainsFunc(asked.Remarks, incomplete) {
		return posted, problem.Invalid(brokenRemarks)
	}
	forge, err := h.numbered(space, asked.Repository, asked.Number)
	if err != nil {
		return posted, err
	}
	return forge.PostReview(asked)
}

func (h *hosting) openIssue(
	space string,
	asked request.Opening,
) (
	posted record.Posted,
	err error,
) {
	if asked.Title == "" {
		return posted, problem.Invalid(noTitle)
	}
	forge, err := h.forge(space, asked.Repository)
	if err != nil {
		return posted, err
	}
	return forge.OpenIssue(asked)
}

func (h *hosting) openPullRequest(
	space string,
	asked request.Opening,
) (
	posted record.Posted,
	err error,
) {
	if asked.Title == "" {
		return posted, problem.Invalid(noTitle)
	}
	if asked.Branch == "" {
		return posted, problem.Invalid(noBranch)
	}
	forge, err := h.forge(space, asked.Repository)
	if err != nil {
		return posted, err
	}
	return forge.OpenPullRequest(asked)
}

func (h *hosting) merge(
	space string,
	asked request.Change,
) (
	posted record.Posted,
	err error,
) {
	if asked.Commit == "" {
		return posted, problem.Invalid(noCommit)
	}
	forge, err := h.numbered(space, asked.Repository, asked.Number)
	if err != nil {
		return posted, err
	}
	return forge.Merge(asked)
}

func (h *hosting) label(
	space string,
	asked request.Change,
) (
	posted record.Posted,
	err error,
) {
	if !known(asked.On) {
		return posted, problem.Invalid(unknownOn)
	}
	forge, err := h.numbered(space, asked.Repository, asked.Number)
	if err != nil {
		return posted, err
	}
	return forge.SetLabels(asked)
}

func (h *hosting) close(
	space string,
	asked request.Change,
) (
	posted record.Posted,
	err error,
) {
	forge, err := h.numbered(space, asked.Repository, asked.Number)
	if err != nil {
		return posted, err
	}
	return forge.CloseIssue(asked.Number)
}
