package splitviewdb

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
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
	return strings.HasSuffix(c.Source, "/"+location.ViewFile)
}
