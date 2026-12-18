package scope

import "time"

type Clock interface {
	Now() time.Time
}
