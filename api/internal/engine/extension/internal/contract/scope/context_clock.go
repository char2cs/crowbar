package scope

import "time"

type ContextClock interface {
	Now() time.Time
}
