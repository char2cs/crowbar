package threadplan

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Record struct {
	ID                      domain.ThreadID
	Space                   string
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
