package structure

import "github.com/char2cs/crowbar/api/internal/domain"

type DueMove struct {
	Thread    string
	RequestID string
	Target    string
	Owner     domain.ExtensionID
	Origin    domain.Origin
	Values    string
	Note      string
	Parked    bool
}
