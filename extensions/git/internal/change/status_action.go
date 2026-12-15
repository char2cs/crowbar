package change

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func (s *Service) statusAction(
	call guest.Call,
	_ string,
) (
	result guest.ActionResult,
	err error,
) {
	payload, err := s.Read(Request{Space: call.SpaceID, Key: ownedKey(call)})
	if err != nil {
		return guest.ActionResult{}, err
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return guest.ActionResult{}, fmt.Errorf("changes: encode status: %w", err)
	}
	return guest.ActionResult{Value: string(encoded)}, nil
}
