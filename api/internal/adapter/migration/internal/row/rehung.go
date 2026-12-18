package row

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const CountRehung = "rehung"

func WithRehung(
	counts migrate.Counts,
	row Row,
) (
	marked migrate.Counts,
) {
	if row.Fate != FateRehungToRoot {
		return counts
	}
	marked = migrate.Counts{CountRehung: 1}
	marked.Add(counts)
	return marked
}
