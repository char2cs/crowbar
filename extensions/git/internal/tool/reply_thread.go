package tool

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

const (
	replyFailed = "agenttools: reply_to_review_thread: %w"
	repliedText = "Replied to review thread %s."
)

func (s *Service) replyToThread(
	call invocation.Call,
	raw string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	in, err := decode[replyArgs](raw)
	if err != nil {
		return answer.ToolOutcome{}, err
	}
	if err = checkBody(NameReply, in.Body); err != nil {
		return answer.ToolOutcome{}, err
	}
	if err = s.deps.Writer.Reply(ownerOf(call), in.ThreadID, commentBy(call, in.Body)); err != nil {
		return answer.ToolOutcome{}, fmt.Errorf(replyFailed, err)
	}
	return done(fmt.Sprintf(repliedText, in.ThreadID)), nil
}
