package deadletter

import "time"

type Clock interface {
	Now() time.Time
}
