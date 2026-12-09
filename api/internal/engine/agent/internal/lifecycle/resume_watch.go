package lifecycle

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"

type ResumeWatch struct {
	ThreadID   string
	ProviderID string
	SessionID  string
	Descriptor *spawn.AliasDescriptor
}
