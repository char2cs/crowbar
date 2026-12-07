package migration

import "strings"

type splitCopy struct {
	source string
	table  string
	target string
}

func (c splitCopy) key() (
	key string,
) {
	return c.source + "#" + c.table
}

func (c splitCopy) fromViewDB() (
	isView bool,
) {
	return strings.HasSuffix(c.source, "/"+viewDBFile)
}
