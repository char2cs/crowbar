package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type Entry struct {
	ThreadID  string
	RequestID string
	Text      string
	Dispatch  string
	Delivery  string
	Carrier   string
	Admit     func(transcript.AliasLedgerState) error
}
