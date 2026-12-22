package process

import (
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

type Command struct {
	Template  string
	Args      []string
	Cwd       string
	Env       []view.Pair
	Stdin     []byte
	TimeoutMs *uint32
}
