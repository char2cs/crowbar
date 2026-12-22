package slot

import "github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier/collection"

type Status = collection.Status

const (
	StatusReady    = collection.StatusReady
	StatusPending  = collection.StatusPending
	StatusTimedOut = collection.StatusTimedOut
	StatusFailed   = collection.StatusFailed
)
