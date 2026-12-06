package partition

import "time"

const (
	firstRetry  = time.Second
	secondRetry = 5 * time.Second
	thirdRetry  = 30 * time.Second
	fourthRetry = 5 * time.Minute
)

func retryDelays() []time.Duration {
	return []time.Duration{firstRetry, secondRetry, thirdRetry, fourthRetry}
}
