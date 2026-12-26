package handoffcorpus

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
)

type HandoffCase struct {
	Workspaces []legacy.Workspace
	Chats      []tree.Chat
	Ledgers    LedgerFake
	Viewed     string
	FailOn     string
}
