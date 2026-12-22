package command

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func encodeChanged(
	value domainsetting.Value,
) (
	fact []byte,
	err error,
) {
	payload, err := json.Marshal(changedPayload{
		Key:   value.Key.String(),
		Space: value.Space,
		Value: value.Raw,
	})
	if err != nil {
		return nil, fmt.Errorf("encode payload: %w", err)
	}
	fact, err = json.Marshal(journal.Envelope{
		ID:      uuid.NewString(),
		Name:    event.SettingChanged,
		Target:  value.Key.String(),
		Space:   journal.SpaceUnlessEmpty(value.Space),
		Payload: payload,
	})
	if err != nil {
		return nil, fmt.Errorf("encode fact: %w", err)
	}
	return fact, nil
}
