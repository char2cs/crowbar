package event

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/trace"
)

type Fact struct {
	ID        string
	Name      Name
	Target    string
	Space     string
	Payload   json.RawMessage
	Trace     trace.ID
	Causation Causation
	Source    string
	Seq       int64
}
