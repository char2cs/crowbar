package apidriver

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiframe"
)

type Frames interface {
	Events() <-chan apiframe.Event
	Reply(
		askID json.RawMessage,
		rendered []byte,
	) error
	Overflowed() bool
}
