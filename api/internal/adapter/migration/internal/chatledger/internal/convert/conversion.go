package convert

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/group"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/output"
)

type chatledgerConversion struct {
	chatID  string
	out     []output.Entry
	skipped []string
	leftOut int
	partial int
	err     error

	current map[string]string
	bound   map[string]bool
	groups  []*group.Group
	byID    map[string]*group.Group
	bySeq   []group.SeqGroup
	agents  map[string]*group.Group
	adopted output.RunnerSet
	latest  time.Time
}
