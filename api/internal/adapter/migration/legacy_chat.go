package migration

type LegacyChat struct {
	ID        string
	Workspace string
	Placement legacyPlacement
}
