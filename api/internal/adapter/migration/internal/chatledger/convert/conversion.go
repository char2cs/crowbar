package convert

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/convert/group"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatimport"
)

type conversion struct {
	chatID  string
	out     []chatimport.Entry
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
	adopted map[string]struct{}
	latest  time.Time
}
