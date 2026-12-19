package split

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
)

type Copy struct {
	Source string
	Table  string
	Target string
}

func (c Copy) Key() (
	key string,
) {
	return c.Source + "#" + c.Table
}

func (c Copy) fromViewDB() (
	isView bool,
) {
	return strings.HasSuffix(c.Source, "/"+viewdb.File)
}
