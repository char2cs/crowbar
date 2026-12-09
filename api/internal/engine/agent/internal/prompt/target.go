package prompt

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"

type Target struct {
	Descriptor *descriptor.Descriptor
	Worktree   string
}
