package handoff

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/handoffrecord"
)

type Sources struct {
	Records    Records
	Placements Chats
	Ledger     handoffrecord.Ledger
	Store      Store
}
