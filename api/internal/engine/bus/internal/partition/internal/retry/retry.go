package retry

import "time"

const (
	firstRetry  = time.Second
	secondRetry = 5 * time.Second
	thirdRetry  = 30 * time.Second
	fourthRetry = 5 * time.Minute
)

func Delays() []time.Duration {
	return []time.Duration{firstRetry, secondRetry, thirdRetry, fourthRetry}
}
