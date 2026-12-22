package store

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type changedFact struct {
	ID      string          `json:"id"`
	Name    event.Name      `json:"name"`
	Target  string          `json:"target"`
	Space   string          `json:"space"`
	Payload json.RawMessage `json:"payload"`
}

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
	fact, err = json.Marshal(changedFact{
		ID:      uuid.NewString(),
		Name:    name,
		Target:  s.ID,
		Space:   s.ID,
		Payload: payload,
	})
	if err != nil {
		return nil, fmt.Errorf("encode fact: %w", err)
	}
	return fact, nil
}
