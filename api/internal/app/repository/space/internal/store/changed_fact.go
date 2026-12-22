package store

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func encodeChanged(
	name event.Name,
	s space.Space,
) (
	fact []byte,
	err error,
) {
	payload, err := json.Marshal(payloadOf(s))
	if err != nil {
		return nil, fmt.Errorf("encode payload: %w", err)
	}
	fact, err = json.Marshal(journal.Envelope{
		ID:      uuid.NewString(),
		Name:    name,
		Target:  s.ID,
		Space:   &s.ID,
		Payload: payload,
	})
	if err != nil {
		return nil, fmt.Errorf("encode fact: %w", err)
	}
	return fact, nil
}
