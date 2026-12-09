package tool

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	defaultWaitSeconds = 50
	minWaitSeconds     = 1
	maxWaitSeconds     = 100
	millisPerSecond    = 1000
	waitFailed         = "agenttools: wait_for_review_comments: %w"
	waitTimedOut       = "No new review comments arrived. Call wait_for_review_comments again to keep watching."
)

func (s *Service) waitForComments(
	call guest.Call,
	raw string,
) (
	outcome guest.ToolOutcome,
	err error,
) {
	in, err := decode[waitArgs](raw)
	if err != nil {
		return guest.ToolOutcome{}, err
	}
	owner := ownerOf(call)
	threads, err := s.deps.Reader.List(owner)
	if err != nil {
		return guest.ToolOutcome{}, fmt.Errorf(waitFailed, err)
	}
	if waiting := needingAttention(threads); len(waiting) > 0 {
		return done(renderPending(waiting)), nil
	}
	waitID, err := s.deps.Pending.Pending(
		waitMillis(in.TimeoutSeconds),
		guest.ToolResult{Text: waitTimedOut},
		owner,
	)
	if err != nil {
		return guest.ToolOutcome{}, fmt.Errorf(waitFailed, err)
	}
	return guest.ToolOutcome{WaitID: waitID}, nil
}

func needingAttention(threads []Thread) []Thread {
	return slices.DeleteFunc(slices.Clone(threads), func(thread Thread) bool {
		return !thread.needsAttention()
	})
}

func waitMillis(seconds int) uint64 {
	if seconds == 0 {
		seconds = defaultWaitSeconds
	}
	return uint64(min(max(seconds, minWaitSeconds), maxWaitSeconds)) * millisPerSecond
}
