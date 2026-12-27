package listing

import "github.com/char2cs/crowbar/extensions/git/internal/diff/scan"

type name struct {
	at      scan.Position
	oldPath string
}

func (n name) is(path string) bool {
	return n.at.Path == path || n.oldPath == path
}
