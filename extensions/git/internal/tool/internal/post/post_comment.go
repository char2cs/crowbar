package post

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/anchor"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

const (
	postFailed    = "agenttools: post_review_comment: %w"
	outlineFailed = "agenttools: post_review_comment: outline: %w"
	postedText    = "Posted review comment %s on %s:%d-%d (%s side)."
)

func (s *Poster) Handle(
	call invocation.Call,
	raw string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	in, err := invoke.Decode[postArgs](raw)
	if err != nil {
		return answer.ToolOutcome{}, err
	}
	side, err := checkPost(in)
	if err != nil {
		return answer.ToolOutcome{}, err
	}
	owner := invoke.OwnerOf(call)
	scope, err := s.deps.Scopes.Scope(owner)
	if err != nil {
		return answer.ToolOutcome{}, fmt.Errorf(outlineFailed, err)
	}
	if err = anchor.ValidateAnchor(scope.Outline, in.FilePath, in.StartLine, in.EndLine, side); err != nil {
		return answer.ToolOutcome{}, err
	}
	stored, err := s.deps.Writer.Post(owner, thread.Posting{
		Comment:   invoke.CommentBy(call, in.Body),
		FilePath:  in.FilePath,
		StartLine: in.StartLine,
		EndLine:   in.EndLine,
		Side:      side,
	})
	if err != nil {
		return answer.ToolOutcome{}, fmt.Errorf(postFailed, err)
	}
	return invoke.Done(fmt.Sprintf(postedText, stored.ID, stored.FilePath, stored.StartLine, stored.EndLine, stored.Side)), nil
}

func checkPost(in postArgs) (
	side thread.Side,
	err error,
) {
	side, err = anchor.ParseSide(in.Side)
	if err != nil {
		return "", err
	}
	if err = anchor.CheckRange(in.StartLine, in.EndLine); err != nil {
		return "", err
	}
	if err = anchor.CheckBody(invoke.NamePost, in.Body); err != nil {
		return "", err
	}
	return side, nil
}
