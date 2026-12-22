package pending

import (
	"time"
)

type Clock interface {
	Now() time.Time
}
