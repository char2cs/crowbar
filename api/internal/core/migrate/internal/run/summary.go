package run

import (
	"fmt"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
)

type Summary struct {
	ID, Version, Outcome, Error string
	Start, End                  time.Time
	LayoutFrom, LayoutTo        int
	Counts                      count.Counts
}

func (s *Summary) outcomeText() string {
	if s.Outcome == "" {
		return "not finished"
	}
	return s.Outcome
}

func (s *Summary) layoutText() string {
	layout := fmt.Sprintf("layout %d", s.LayoutFrom)
	if s.Outcome == "" {
		return layout
	}
	return layout + fmt.Sprintf(" -> %d", s.LayoutTo)
}

func (s *Summary) Describe() string {
	if s == nil {
		return "none"
	}
	parts := []string{s.ID, s.outcomeText(), s.layoutText()}
	if s.Version != "" {
		parts = append(parts, "version "+s.Version)
	}
	if len(s.Counts) > 0 {
		parts = append(parts, "counts "+s.Counts.Text())
	}
	if s.Error != "" {
		parts = append(parts, "error: "+s.Error)
	}
	return strings.Join(parts, "   ")
}

func (s *Summary) Fold(
	r ledger.Record,
) {
	switch r.Kind {
	case ledger.KindStepDone:
		s.Counts.Add(r.Counts)
	case ledger.KindRunEnd:
		s.End, s.Outcome, s.Error, s.LayoutTo = r.At, r.Outcome, r.Error, ledger.LayoutOf(r.To)
	}
}

const IDLayout = "20060102T150405.000000000Z"
