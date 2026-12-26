package fact

import "time"

type Clock interface {
	Now() time.Time
}
