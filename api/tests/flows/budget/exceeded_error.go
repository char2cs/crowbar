package budget

import (
	"errors"
	"fmt"
	"time"
)

var ErrNoSamples = errors.New("budget: no samples were measured")

type ExceededError struct {
	Name     string
	Observed time.Duration
	Limit    time.Duration
}

func (e *ExceededError) Error() string {
	return fmt.Sprintf("budget: %s p%d is %v, over the %v budget", e.Name, Percentile, e.Observed, e.Limit)
}
