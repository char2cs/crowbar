package descriptor

import (
	"fmt"
	"io"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type stickyWriter struct {
	w   io.Writer
	err error
}

func (s *stickyWriter) printf(
	format string,
	a ...any,
) {
	if s.err == nil {
		_, s.err = fmt.Fprintf(s.w, format, a...)
	}
}

func (s *stickyWriter) report(
	r descriptor.Report,
) {
	status := "ok"
	if !r.OK() {
		status = "BLOCKED"
	}
	where := "shipped"
	if r.Source != "" {
		where = r.Source
	}
	s.printf("%s (%s): %s\n", r.ID, where, status)
	for _, f := range r.Findings {
		s.printf("  %s %s at %s (line %d): %s\n", f.Severity, f.Rule, f.Path, f.Line, f.Message)
		if f.Hint != "" {
			s.printf("      hint: %s\n", f.Hint)
		}
	}
}

func (s *stickyWriter) steps(
	rep descriptor.LiveReport,
) {
	for _, st := range rep.Steps {
		s.printf("  %-4s %-15s %6.1fs  %s\n", st.Status, st.Name, st.Elapsed.Seconds(), st.Detail)
	}
}
