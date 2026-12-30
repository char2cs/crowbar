package clock

import "time"

type Zone interface {
	Resolve(wall string) (moment time.Time, err error)
	Wall(moment time.Time) (wall string)
	Changed() (changes <-chan struct{})
}
