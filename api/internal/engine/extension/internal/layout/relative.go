package layout

import (
	"io/fs"
	"strings"
)

const backslash = `\`

func Relative(
	rel string,
) bool {
	return fs.ValidPath(rel) && rel != "." && !strings.Contains(rel, backslash)
}
