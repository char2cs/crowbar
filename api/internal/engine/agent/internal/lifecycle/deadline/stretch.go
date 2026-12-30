package deadline

import "time"

type stretch struct {
	since time.Time
	stop  func()
}
