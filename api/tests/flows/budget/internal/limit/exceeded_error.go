package limit

import (
	"errors"
	"fmt"
)

var ErrNoSamples = errors.New("budget: no samples were measured")

type ExceededError struct {
	Row      Row
	Observed int64
}

func (e *ExceededError) Error() string {
	return fmt.Sprintf("budget: %s %s is %s, over the %s budget", e.Row.Name, e.Row.Statistic(), e.Row.Format(e.Observed), e.Row.Format(e.Row.Limit))
}
