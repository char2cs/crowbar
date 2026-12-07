package migration

import (
	"time"
)

type chatledgerConversion struct {
	chatID  string
	out     []chatledgerEntry
	skipped []string
	leftOut int
	partial int
	err     error

	current map[string]string
	bound   map[string]bool
	groups  []*chatledgerGroup
	byID    map[string]*chatledgerGroup
	bySeq   []chatledgerSeqGroup
	agents  map[string]*chatledgerGroup
	adopted ChatledgerRunnerSet
	latest  time.Time
}
