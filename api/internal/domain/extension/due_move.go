package extension

import (
	"github.com/char2cs/crowbar/api/internal/domain/origin"
)

type DueMove struct {
	Thread    string
	RequestID string
	Target    string
	Owner     ID
	Origin    origin.Origin
	Values    string
	Note      string
	Parked    bool
}
