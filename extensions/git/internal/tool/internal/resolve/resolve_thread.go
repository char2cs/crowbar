package resolve

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
)

const (
	resolveFailed = "agenttools: resolve_review_thread: %w"
	resolvedText  = "Resolved review thread %s."
)

func (s *Resolver) Handle(
	call guest.Call,
	raw string,
) (
	outcome guest.ToolOutcome,
	err error,
) {
	in, err := invoke.Decode[resolveArgs](raw)
	if err != nil {
		return guest.ToolOutcome{}, err
	}
	if err = s.deps.Writer.Resolve(invoke.OwnerOf(call), in.ThreadID); err != nil {
		return guest.ToolOutcome{}, fmt.Errorf(resolveFailed, err)
	}
	return invoke.Done(fmt.Sprintf(resolvedText, in.ThreadID)), nil
}
