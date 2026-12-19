package clock

import "time"

type Clock interface {
	Now() time.Time
	Sleep(pause time.Duration)
}
