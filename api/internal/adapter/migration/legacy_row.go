package migration

type LegacyRow struct {
	ID        string
	Class     LegacyClass
	Fate      LegacyFate
	ProjectID string
}
