package migration

type chatledgerLegacySource struct {
	db, table string
	cols      chatledgerLegacyTable
	where     string
	args      []any
}
