package draft

import (
	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"
)

type Chat struct {
	thread.ChatRecord
	ParentID string `json:"parentId,omitempty"`
	Order    int    `json:"order"`
}
