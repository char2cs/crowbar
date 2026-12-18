package prompt

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type Entry struct {
	ThreadID  string
	RequestID string
	Text      string
	Dispatch  string
	Delivery  string
	Carrier   string
	Admit     func(ledger.State) error
}
