package table

type chatledgerLegacySource struct {
	db, table string
	cols      Table
	where     string
	args      []any
}
