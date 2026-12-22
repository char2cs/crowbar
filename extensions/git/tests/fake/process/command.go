package process

import (
	"github.com/char2cs/crowbar/extensions/git/tests/fake/pair"
)

type Command struct {
	Template  string
	Args      []string
	Cwd       string
	Env       []pair.Pair
	Stdin     []byte
	TimeoutMs *uint32
}
