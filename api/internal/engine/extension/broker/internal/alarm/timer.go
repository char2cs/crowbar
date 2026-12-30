package alarm

import "time"

type Timer interface {
	Arm(at time.Time) (err error)
	Fired() (wakes <-chan struct{})
	Close() (err error)
}
