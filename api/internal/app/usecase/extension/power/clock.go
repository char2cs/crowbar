package power

import "time"

type Clock interface {
	Now() time.Time
}
