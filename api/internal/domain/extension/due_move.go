package extension

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type DueMove struct {
	Thread    string
	RequestID string
	Target    string
	Owner     ID
	Origin    event.Origin
	Values    string
	Note      string
	Parked    bool
}
