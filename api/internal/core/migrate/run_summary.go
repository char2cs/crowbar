package migrate

import (
	"fmt"
	"strings"
	"time"
)

type RunSummary struct {
	ID, Version, Outcome, Error string
	Start, End                  time.Time
	LayoutFrom, LayoutTo        int
	Counts                      Counts
}

func (s *RunSummary) outcomeText() string {
	if s.Outcome == "" {
		return "not finished"
	}
	return s.Outcome
}

func (s *RunSummary) layoutText() string {
	layout := fmt.Sprintf("layout %d", s.LayoutFrom)
	if s.Outcome == "" {
		return layout
	}
	return layout + fmt.Sprintf(" -> %d", s.LayoutTo)
}

func (s *RunSummary) describe() string {
	if s == nil {
		return "none"
	}
	parts := []string{s.ID, s.outcomeText(), s.layoutText()}
	if s.Version != "" {
		parts = append(parts, "version "+s.Version)
	}
	if len(s.Counts) > 0 {
		parts = append(parts, "counts "+countsText(s.Counts))
	}
	if s.Error != "" {
		parts = append(parts, "error: "+s.Error)
	}
	return strings.Join(parts, "   ")
}

func (s *RunSummary) fold(
	r record,
) {
	switch r.Kind {
	case kindStepDone:
		s.Counts.Add(r.Counts)
	case kindRunEnd:
		s.End, s.Outcome, s.Error, s.LayoutTo = r.At, r.Outcome, r.Error, layoutOf(r.To)
	}
}
