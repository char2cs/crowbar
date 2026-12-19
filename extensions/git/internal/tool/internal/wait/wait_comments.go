package wait

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/render"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

const (
	defaultWaitSeconds = 50
	minWaitSeconds     = 1
	maxWaitSeconds     = 100
	millisPerSecond    = 1000
	waitFailed         = "agenttools: wait_for_review_comments: %w"
	waitTimedOut       = "No new review comments arrived. Call wait_for_review_comments again to keep watching."
)

func (s *Waiter) Handle(
	call invocation.Call,
	raw string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	in, err := invoke.Decode[waitArgs](raw)
	if err != nil {
		return answer.ToolOutcome{}, err
	}
	owner := invoke.OwnerOf(call)
	threads, err := s.deps.Reader.List(owner)
	if err != nil {
		return answer.ToolOutcome{}, fmt.Errorf(waitFailed, err)
	}
	if waiting := needingAttention(threads); len(waiting) > 0 {
		return invoke.Done(render.RenderPending(waiting)), nil
	}
	waitID, err := s.deps.Pending.Pending(
		waitMillis(in.TimeoutSeconds),
		answer.ToolResult{Text: waitTimedOut},
		owner,
	)
	if err != nil {
		return answer.ToolOutcome{}, fmt.Errorf(waitFailed, err)
	}
	return answer.ToolOutcome{WaitID: waitID}, nil
}

func needingAttention(threads []thread.Thread) []thread.Thread {
	return slices.DeleteFunc(slices.Clone(threads), func(thread thread.Thread) bool {
		return !thread.NeedsAttention()
	})
}

func waitMillis(seconds int) uint64 {
	if seconds == 0 {
		seconds = defaultWaitSeconds
	}
	return uint64(min(max(seconds, minWaitSeconds), maxWaitSeconds)) * millisPerSecond
}
