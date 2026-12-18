package reply

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/anchor"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
)

const (
	replyFailed = "agenttools: reply_to_review_thread: %w"
	repliedText = "Replied to review thread %s."
)

func (s *Replier) Handle(
	call guest.Call,
	raw string,
) (
	outcome guest.ToolOutcome,
	err error,
) {
	in, err := invoke.Decode[replyArgs](raw)
	if err != nil {
		return guest.ToolOutcome{}, err
	}
	if err = anchor.CheckBody(invoke.NameReply, in.Body); err != nil {
		return guest.ToolOutcome{}, err
	}
	if err = s.deps.Writer.Reply(invoke.OwnerOf(call), in.ThreadID, invoke.CommentBy(call, in.Body)); err != nil {
		return guest.ToolOutcome{}, fmt.Errorf(replyFailed, err)
	}
	return invoke.Done(fmt.Sprintf(repliedText, in.ThreadID)), nil
}
