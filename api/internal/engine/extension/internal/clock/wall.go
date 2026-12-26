package clock

import (
	"time"
)

func NewWall() Clock {
	return wallClock{now: time.Now}
}
