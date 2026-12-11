package budget

import (
	"fmt"
	"time"
)

func Check(
	name string,
	samples Samples,
	limit time.Duration,
) error {
	observed, found := samples.Percentile(Percentile)
	if !found {
		return fmt.Errorf("check %s: %w", name, ErrNoSamples)
	}
	if observed > limit {
		return &ExceededError{Name: name, Observed: observed, Limit: limit}
	}
	return nil
}
