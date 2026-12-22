package snapshot

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

const CountRehung = "rehung"

func WithRehung(
	counts tally.Counts,
	row Row,
) (
	marked tally.Counts,
) {
	if row.Fate != FateRehungToRoot {
		return counts
	}
	marked = tally.Counts{CountRehung: 1}
	marked.Add(counts)
	return marked
}

type Row struct {
	ID        string
	Class     Class
	Fate      Fate
	ProjectID string
}
