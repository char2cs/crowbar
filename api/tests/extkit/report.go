package extkit

import (
	"errors"
	"strings"
)

const (
	skippedPrefix    = "skipped: "
	skippedSeparator = "; "
	reasonOpen       = " ("
	reasonClose      = ")"
)

type Report struct {
	skipped []SkippedStep
}

func (r *Report) Record(
	step string,
	err error,
) (
	skipped bool,
	failure error,
) {
	if errors.Is(err, ErrNotApplicable) {
		r.skipped = append(r.skipped, SkippedStep{Step: step, Reason: err.Error()})
		return true, nil
	}
	return false, err
}

func (r *Report) Skipped() []SkippedStep {
	return append([]SkippedStep(nil), r.skipped...)
}

func (r *Report) Line() string {
	if len(r.skipped) == 0 {
		return ""
	}
	entries := make([]string, 0, len(r.skipped))
	for _, entry := range r.skipped {
		entries = append(entries, entry.Step+reasonOpen+entry.Reason+reasonClose)
	}
	return skippedPrefix + strings.Join(entries, skippedSeparator)
}
