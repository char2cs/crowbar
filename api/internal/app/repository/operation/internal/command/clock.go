package command

import "time"

type Clock interface {
	Now() time.Time
}
