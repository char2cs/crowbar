package tool

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

const (
	postFailed    = "agenttools: post_review_comment: %w"
	outlineFailed = "agenttools: post_review_comment: outline: %w"
	postedText    = "Posted review comment %s on %s:%d-%d (%s side)."
)

func (s *Service) postComment(
	call invocation.Call,
	raw string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	in, err := decode[postArgs](raw)
	if err != nil {
		return answer.ToolOutcome{}, err
	}
	side, err := checkPost(in)
	if err != nil {
		return answer.ToolOutcome{}, err
	}
	owner := ownerOf(call)
	scope, err := s.deps.Scopes.Scope(owner)
	if err != nil {
		return answer.ToolOutcome{}, fmt.Errorf(outlineFailed, err)
	}
	if err = validateAnchor(scope.Outline, in.FilePath, in.StartLine, in.EndLine, side); err != nil {
		return answer.ToolOutcome{}, err
	}
	stored, err := s.deps.Writer.Post(owner, Posting{
		Comment:   commentBy(call, in.Body),
		FilePath:  in.FilePath,
		StartLine: in.StartLine,
		EndLine:   in.EndLine,
		Side:      side,
	})
	if err != nil {
		return answer.ToolOutcome{}, fmt.Errorf(postFailed, err)
	}
	return done(fmt.Sprintf(postedText, stored.ID, stored.FilePath, stored.StartLine, stored.EndLine, stored.Side)), nil
}

func checkPost(in postArgs) (
	side Side,
	err error,
) {
	side, err = parseSide(in.Side)
	if err != nil {
		return "", err
	}
	if err = checkRange(in.StartLine, in.EndLine); err != nil {
		return "", err
	}
	if err = checkBody(NamePost, in.Body); err != nil {
		return "", err
	}
	return side, nil
}
