package migration

import (
	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"
)

type corpusChat struct {
	thread.ChatRecord
	ParentID string `json:"parentId,omitempty"`
	Order    int    `json:"order"`
}
