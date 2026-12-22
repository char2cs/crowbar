package reconcile

import (
	"context"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type RemovedTerminals interface {
	SessionsOfFolder(
		folderID string,
	) []domainterminal.FolderSession
	Kill(
		ctx context.Context,
		sessionID string,
	) error
}
