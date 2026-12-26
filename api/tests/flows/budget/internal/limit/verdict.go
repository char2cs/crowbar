package limit

import (
	"fmt"
)

type Verdict struct {
	Row      Row
	Observed int64
	Count    int
	Detail   string
	Judged   bool
	Failure  error
}

func Timed(
	row Row,
	samples Samples,
	failure error,
) Verdict {
	observed, found := samples.Percentile(row.Percentile)
	if !found {
		return Verdict{Row: row, Failure: failure}
	}
	return Verdict{Row: row, Observed: int64(observed), Count: len(samples), Failure: failure}
}

func Sized(
	row Row,
	observed int64,
	detail string,
) Verdict {
	return Verdict{Row: row, Observed: observed, Count: 1, Detail: detail}
}

func (v Verdict) Err() error {
	if v.Failure != nil {
		return fmt.Errorf("check %s: %w", v.Row.Name, v.Failure)
	}
	if v.Judged {
		return nil
	}
	if v.Count == 0 {
		return fmt.Errorf("check %s: %w", v.Row.Name, ErrNoSamples)
	}
	if v.Observed > v.Row.Limit {
		return &ExceededError{Row: v.Row, Observed: v.Observed}
	}
	return nil
}

func (v Verdict) String() string {
	outcome := "ok"
	if v.Err() != nil {
		outcome = "FAIL"
	}
	line := fmt.Sprintf("%-4s %-28s observed %-12s limit %-10s %s of %d",
		outcome, v.Row.Name, v.Row.Format(v.Observed), v.Row.Format(v.Row.Limit), v.Row.Statistic(), v.Count)
	if v.Detail == "" {
		return line
	}
	return line + " (" + v.Detail + ")"
}
