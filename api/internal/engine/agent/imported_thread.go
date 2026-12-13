package agent

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type ImportedThread struct {
	ID                      domain.ThreadID
	Space                   string
	Placement               folder.Placement
	Title                   string
	TitleLocked             bool
	CreatedAt               time.Time
	Cwd                     string
	ProviderID              string
	Model                   string
	Effort                  string
	PermissionLevel         string
	PermissionLevelExplicit bool
	Surface                 string
}
