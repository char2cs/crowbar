package migrate

import (
	"time"
)

type RunSummary struct {
	ID, Version, Outcome, Error string
	Start, End                  time.Time
	LayoutFrom, LayoutTo        int
	Counts                      Counts
}
