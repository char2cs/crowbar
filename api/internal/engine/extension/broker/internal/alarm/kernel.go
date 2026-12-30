package alarm

import "time"

type kernel interface {
	Set(at time.Time) (err error)
	Wait() (err error)
	Close() (err error)
}
