package resolve

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/tool/invoke"
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
)

const (
	resolveFailed = "agenttools: resolve_review_thread: %w"
	resolvedText  = "Resolved review thread %s."
)

func (s *Resolve) Handle(
	call invocation.Call,
	raw string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	in, err := invoke.Decode[resolveArgs](raw)
	if err != nil {
		return answer.ToolOutcome{}, err
	}
	if err = s.deps.Writer.Resolve(invoke.OwnerOf(call), in.ThreadID); err != nil {
		return answer.ToolOutcome{}, fmt.Errorf(resolveFailed, err)
	}
	return invoke.Done(fmt.Sprintf(resolvedText, in.ThreadID)), nil
}
