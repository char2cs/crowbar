package change

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func (s *Service) statusAction(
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
	encoded, err := codec.EncodeJSON(payload)
	if err != nil {
		return answer.ActionResult{}, fmt.Errorf("changes: encode status: %w", err)
	}
	return answer.ActionResult{Value: string(encoded)}, nil
}
