package event

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Fact struct {
	ID        string
	Name      Name
	Target    string
	Space     string
	Payload   json.RawMessage
	Trace     domain.TraceID
	Causation Causation
	Source    string
	Seq       int64
}
