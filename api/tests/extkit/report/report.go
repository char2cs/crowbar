package report

import (
	"errors"
	"strings"

	"github.com/char2cs/crowbar/api/tests/extkit/install"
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

func SkipOf(
	step string,
	err error,
) (
	skip SkippedStep,
	skipped bool,
) {
	if !errors.Is(err, install.ErrNotApplicable) {
		return SkippedStep{}, false
	}
	return SkippedStep{Step: step, Reason: err.Error()}, true
}

func (r *Report) Record(
	skip SkippedStep,
) {
	r.skipped = append(r.skipped, skip)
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
