package transcript

import "time"

type turnRowFact[B any] struct {
	seq    int64
	at     time.Time
	turnID string
	body   B
}
