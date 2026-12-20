package payload

import (
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

type MergeBox struct {
	Parent      *string        `json:"parent"`
	Merged      bool           `json:"merged"`
	Strategy    scope.Strategy `json:"strategy"`
	Blocked     *string        `json:"blocked"`
	Uncommitted []string       `json:"uncommitted"`
	Work        Work           `json:"work"`
	Working     *string        `json:"working"`
	Error       *string        `json:"error"`
}
