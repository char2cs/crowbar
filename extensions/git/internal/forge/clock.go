package forge

import "time"

type Clock interface {
	Now() time.Time
}
