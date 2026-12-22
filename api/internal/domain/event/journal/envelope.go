package journal

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Envelope struct {
	ID      string          `json:"id"`
	Name    event.Name      `json:"name"`
	Target  string          `json:"target"`
	Space   *string         `json:"space,omitempty"`
	Payload json.RawMessage `json:"payload"`
}

func SpaceUnlessEmpty(
	space string,
) *string {
	if space == "" {
		return nil
	}
	return &space
}
