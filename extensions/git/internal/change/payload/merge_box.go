package payload

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type MergeBox struct {
	Parent      *string       `json:"parent"`
	Merged      bool          `json:"merged"`
	Strategy    lock.Strategy `json:"strategy"`
	Blocked     *string       `json:"blocked"`
	Uncommitted []string      `json:"uncommitted"`
	Work        Work          `json:"work"`
	Working     *string       `json:"working"`
	Error       *string       `json:"error"`
}
