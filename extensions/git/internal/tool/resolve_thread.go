package tool

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

const (
	resolveFailed = "agenttools: resolve_review_thread: %w"
	resolvedText  = "Resolved review thread %s."
)

func (s *Service) resolveThread(
	call invocation.Call,
	raw string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	in, err := decode[resolveArgs](raw)
	if err != nil {
		return answer.ToolOutcome{}, err
	}
	if err = s.deps.Writer.Resolve(ownerOf(call), in.ThreadID); err != nil {
		return answer.ToolOutcome{}, fmt.Errorf(resolveFailed, err)
	}
	return done(fmt.Sprintf(resolvedText, in.ThreadID)), nil
}
