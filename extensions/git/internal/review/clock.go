package review

import "time"

type Clock interface {
	Now() time.Time
}
