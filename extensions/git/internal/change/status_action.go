package change

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func (s *reader) statusAction(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	payload, err := s.Read(Request{Space: call.SpaceID, Key: ownedKey(call)})
	if err != nil {
		return answer.ActionResult{}, err
	}
	payload.Title = s.titleOf(call.ThreadID)
	encoded, err := codec.EncodeJSON(payload)
	if err != nil {
		return answer.ActionResult{}, fmt.Errorf("changes: encode status: %w", err)
	}
	return answer.ActionResult{Value: string(encoded)}, nil
}

func (s *reader) titleOf(threadID string) string {
	if threadID == "" {
		return ""
	}
	thread, err := s.deps.Titles.Get(threadID)
	if err != nil {
		s.deps.Logger.Warn(fmt.Sprintf("changes: title of thread %s (continuing): %v", threadID, err))
		return ""
	}
	return thread.Title
}
