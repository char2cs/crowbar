package runnerexit

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type ResumeWatch struct {
	ThreadID   string
	ProviderID string
	SessionID  string
	Descriptor *descriptor.Descriptor
}
