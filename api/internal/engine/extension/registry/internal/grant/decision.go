package grant

import "time"

type Decision struct {
	Client string
	At     time.Time
}
