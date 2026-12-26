package installation

import "time"

type Clock interface {
	Now() time.Time
}
