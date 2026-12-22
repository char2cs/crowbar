package budget

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
)

var errUnmeasured = errors.New("budget: no probe reported this row")

type Probe interface {
	Rows() []limit.Row
	Measure(
		ctx context.Context,
	) (
		[]limit.Verdict,
		error,
	)
}

type Suite interface {
	Unchecked() (
		[]string,
		error,
	)
	Run(
		ctx context.Context,
	) (
		[]limit.Verdict,
		error,
	)
}

type suite struct {
	rows   []limit.Row
	module string
	probes []Probe
}

func NewSuite(
	rows []limit.Row,
	module string,
	probes ...Probe,
) Suite {
	return &suite{rows: rows, module: module, probes: probes}
}

func (s *suite) Unchecked() (
	names []string,
	err error,
) {
	for _, row := range s.rows {
		checked, checkErr := s.checked(row)
		if checkErr != nil {
			return nil, checkErr
		}
		if !checked {
			names = append(names, row.Name)
		}
	}
	return names, nil
}

func (s *suite) checked(
	row limit.Row,
) (
	checked bool,
	err error,
) {
	if row.Test != "" {
		return declared(s.module, row)
	}
	return slices.ContainsFunc(s.probes, func(probe Probe) bool {
		return slices.ContainsFunc(probe.Rows(), func(measured limit.Row) bool { return measured.Name == row.Name })
	}), nil
}

func (s *suite) Run(
	ctx context.Context,
) (
	verdicts []limit.Verdict,
	err error,
) {
	measured := map[string]limit.Verdict{}
	var failures []error
	for _, probe := range s.probes {
		made, probeErr := probe.Measure(ctx)
		failures = append(failures, probeErr)
		for _, verdict := range made {
			measured[verdict.Row.Name] = verdict
		}
	}
	for _, row := range s.rows {
		verdicts = append(verdicts, s.verdictOf(ctx, row, measured))
	}
	if err = errors.Join(failures...); err != nil {
		return verdicts, fmt.Errorf("run budgets: %w", err)
	}
	return verdicts, nil
}

func (s *suite) verdictOf(
	ctx context.Context,
	row limit.Row,
	measured map[string]limit.Verdict,
) limit.Verdict {
	if row.Test != "" {
		return runExternal(ctx, s.module, row)
	}
	verdict, found := measured[row.Name]
	if !found {
		return limit.Verdict{Row: row, Failure: errUnmeasured}
	}
	return verdict
}
