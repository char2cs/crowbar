package testutil

import ()

const SquashSubject = "Squash merge feat"

func ChildWork(f *Fixture) {
	f.Commit(f.Child, "b.txt", "b\n")
}
