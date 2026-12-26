package permission

import "time"

type Clock interface {
	Now() time.Time
}
