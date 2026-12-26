package creation

import "time"

type ImportSpec struct {
	ID                      string
	SpaceID                 string
	Folder                  string
	ParentThread            string
	Order                   int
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
