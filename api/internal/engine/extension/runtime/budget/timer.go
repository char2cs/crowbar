package budget

import "time"

type Timer interface {
	Stop() (wasActive bool)
	Reset(delay time.Duration) (wasActive bool)
}
