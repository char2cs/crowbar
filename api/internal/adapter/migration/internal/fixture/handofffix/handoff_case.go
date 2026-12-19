package handofffix

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

type HandoffCase struct {
	Workspaces []workspace.Workspace
	Chats      []chat.Chat
	Ledgers    LedgerFake
	Viewed     string
	FailOn     string
}
