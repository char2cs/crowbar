package alarm

import (
	"errors"
	"time"
)

var errClockSet = errors.New("the clock was set")

type kernel interface {
	Set(at time.Time) (err error)
	Wait() (err error)
	Close() (err error)
}
