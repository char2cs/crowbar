package joinfix

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fixture/rootfix"
)

const SquashSubject = "Squash merge feat"

func ChildWork(f *rootfix.Fixture) {
	f.Commit(f.Child, "b.txt", "b\n")
}
