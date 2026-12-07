package migrate

import "time"

type runEnd struct {
	run     string
	outcome string
	detail  string
}

func (e runEnd) record(
	at time.Time,
	layout int,
	counts Counts,
) record {
	return record{Kind: kindRunEnd, At: at, Run: e.run, To: &layout, Counts: counts, Outcome: e.outcome, Error: e.detail}
}
