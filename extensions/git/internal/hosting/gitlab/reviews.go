package gitlab

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/gitlab/sent"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/gitlab/shape"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/internal/rest"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	methodDelete = "DELETE"

	verdictApprove = "approve"
	verdictComment = "comment"
	verdictChanges = "request-changes"
	changesHeading = "Changes requested."
	textPosition   = "text"

	verdictReason  = "verdict must be approve, comment or request-changes"
	emptyReason    = "a comment review needs text or remarks"
	approvedReason = "You have approved merge request !%d already. Nothing was posted."
	barredReason   = "GitLab does not let you approve merge request !%d. Nothing was posted."
	draftsReason   = "You have unpublished review comments on !%d. Publish or discard them first; nothing was posted."
	outsideReason  = "Line %d of %s isn't part of the changes, so a remark can't stand there. Nothing was posted."
	refusedReason  = "GitLab refused your approval of !%d. Nothing was posted."
)

func wordsOf(asked request.Review) (
	words string,
	err error,
) {
	switch asked.Verdict {
	case verdictApprove:
		return asked.Text, nil
	case verdictChanges:
		return strings.TrimSpace(changesHeading + "\n\n" + asked.Text), nil
	case verdictComment:
		silent := asked.Text == "" && len(asked.Remarks) == 0
		if silent {
			return "", problem.Invalid(emptyReason)
		}
		return asked.Text, nil
	}
	return "", problem.Invalid(verdictReason)
}

func (g *gitlab) PostReview(asked request.Review) (
	posted record.Posted,
	err error,
) {
	words, err := wordsOf(asked)
	if err != nil {
		return posted, err
	}
	found, err := g.unmoved(asked.Number, asked.Commit)
	if err != nil {
		return posted, err
	}
	if err = g.approvable(asked); err != nil {
		return posted, err
	}
	drafts, err := g.drafts(asked, words, found.DiffRefs)
	if err != nil {
		return posted, err
	}
	if err = g.stand(asked, drafts); err != nil {
		return posted, err
	}
	return record.Posted{Number: asked.Number, URL: found.WebURL, Commit: asked.Commit, Verdict: asked.Verdict}, nil
}

func (g *gitlab) approvable(asked request.Review) error {
	if asked.Verdict != verdictApprove {
		return nil
	}
	approvals := struct {
		Approved bool `json:"user_has_approved"`
		Can      bool `json:"user_can_approve"`
	}{}
	if err := g.client.Get(g.path("/merge_requests/%d/approvals", asked.Number), &approvals); err != nil {
		return err
	}
	if approvals.Approved {
		return problem.Refused(fmt.Sprintf(approvedReason, asked.Number))
	}
	if !approvals.Can {
		return problem.Refused(fmt.Sprintf(barredReason, asked.Number))
	}
	return nil
}

func (g *gitlab) drafts(
	asked request.Review,
	words string,
	refs shape.Refs,
) (
	drafts []sent.Draft,
	err error,
) {
	drafts, err = g.remarks(asked, refs)
	if err != nil {
		return nil, err
	}
	if words != "" {
		drafts = append(drafts, sent.Draft{Note: words})
	}
	if len(drafts) == 0 {
		return nil, nil
	}
	waiting, _, err := rest.Pages[shape.Note](g.client, g.path("/merge_requests/%d/draft_notes", asked.Number), 1)
	if err != nil {
		return nil, err
	}
	if len(waiting) > 0 {
		return nil, problem.Refused(fmt.Sprintf(draftsReason, asked.Number))
	}
	return drafts, nil
}

func (g *gitlab) remarks(
	asked request.Review,
	refs shape.Refs,
) (
	drafts []sent.Draft,
	err error,
) {
	if len(asked.Remarks) == 0 {
		return nil, nil
	}
	diffs, _, err := rest.Pages[shape.Diff](g.client, g.path("/merge_requests/%d/diffs", asked.Number), rest.MostPages)
	if err != nil {
		return nil, err
	}
	for _, remark := range asked.Remarks {
		position, err := placed(diffs, remark, refs)
		if err != nil {
			return nil, err
		}
		drafts = append(drafts, sent.Draft{Note: remark.Text, Position: &position})
	}
	return drafts, nil
}

func placed(
	diffs []shape.Diff,
	remark request.Remark,
	refs shape.Refs,
) (
	position sent.Position,
	err error,
) {
	outside := problem.Invalid(fmt.Sprintf(outsideReason, remark.Line, remark.Path))
	index := slices.IndexFunc(diffs, func(file shape.Diff) bool { return file.NewPath == remark.Path })
	if index < 0 {
		return position, outside
	}
	old, shown := commentable(diffs[index].Diff)[remark.Line]
	if !shown {
		return position, outside
	}
	return sent.Position{
		PositionType: textPosition,
		BaseSha:      refs.BaseSha,
		HeadSha:      refs.HeadSha,
		StartSha:     refs.StartSha,
		NewPath:      remark.Path,
		OldPath:      diffs[index].OldPath,
		NewLine:      remark.Line,
		OldLine:      old,
	}, nil
}

func (g *gitlab) stand(
	asked request.Review,
	drafts []sent.Draft,
) error {
	made, err := g.write(asked.Number, drafts)
	if err != nil {
		return errors.Join(err, g.discard(asked.Number, made))
	}
	if err = g.approve(asked); err != nil {
		return errors.Join(err, g.discard(asked.Number, made))
	}
	if err = g.publish(asked.Number, made); err != nil {
		return errors.Join(err, g.withdraw(asked), g.discard(asked.Number, made))
	}
	return nil
}

func (g *gitlab) write(
	number int,
	drafts []sent.Draft,
) (
	made []int64,
	err error,
) {
	for _, draft := range drafts {
		note := shape.Note{}
		if err = g.client.Send(methodPost, g.path("/merge_requests/%d/draft_notes", number), draft, &note); err != nil {
			return made, err
		}
		made = append(made, note.ID)
	}
	return made, nil
}

func (g *gitlab) discard(
	number int,
	made []int64,
) (
	left error,
) {
	for _, id := range made {
		var gone any
		err := g.client.Send(methodDelete, g.path("/merge_requests/%d/draft_notes/%d", number, id), struct{}{}, &gone)
		left = errors.Join(left, err)
	}
	return left
}

func (g *gitlab) post(
	at string,
	body any,
) error {
	var answered any
	return g.client.Send(methodPost, at, body, &answered)
}

func (g *gitlab) approve(asked request.Review) error {
	if asked.Verdict != verdictApprove {
		return nil
	}
	body := struct {
		Sha string `json:"sha"`
	}{asked.Commit}
	err := g.post(g.path("/merge_requests/%d/approve", asked.Number), body)
	if err == nil {
		return nil
	}
	if _, signedOut := g.viewer(); signedOut != nil {
		return err
	}
	return problem.Refused(fmt.Sprintf(refusedReason, asked.Number))
}

func (g *gitlab) withdraw(asked request.Review) error {
	if asked.Verdict != verdictApprove {
		return nil
	}
	return g.post(g.path("/merge_requests/%d/unapprove", asked.Number), struct{}{})
}

func (g *gitlab) publish(
	number int,
	made []int64,
) error {
	if len(made) == 0 {
		return nil
	}
	return g.post(g.path("/merge_requests/%d/draft_notes/bulk_publish", number), struct{}{})
}
