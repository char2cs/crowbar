package prompt

import "time"

type AnswerClock struct {
	Now   func() time.Time
	After func(time.Duration) <-chan time.Time
}
