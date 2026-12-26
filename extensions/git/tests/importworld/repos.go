package importworld

import (
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

func (w *World) TopLevel(dir string) (
	top string,
	found bool,
	err error,
) {
	top, found = w.Tops[dir]
	return top, found, w.TopErr
}

func (w *World) Bare(dir string) bool {
	return dir == w.BarePath
}

func (w *World) Verify(
	_ string,
	rev string,
) bool {
	return w.Verified[rev]
}

func (w *World) HeadRef(_ string) (
	ref string,
	found bool,
) {
	return w.Head, w.Head != ""
}

func (w *World) HasLocalBranch(
	_ string,
	branch string,
) (
	exists bool,
	err error,
) {
	return w.Local[branch], nil
}

func (w *World) HasTrackingBranch(
	_ string,
	branch string,
) (
	exists bool,
	err error,
) {
	return w.Tracking[branch], nil
}

func (w *World) ResolveHolder(
	_ string,
	branch string,
) (
	holder checkout.Holder,
	err error,
) {
	return w.Holders[branch], nil
}

func (w *World) HolderIn(
	_ string,
	_ []checkout.Entry,
	branch string,
) (
	holder checkout.Holder,
	err error,
) {
	return w.Holders[branch], nil
}

func (w *World) AddExisting(
	_ string,
	path string,
	_ string,
) (
	added checkout.Added,
	err error,
) {
	if w.AddErr != nil {
		return checkout.Added{}, w.AddErr
	}
	w.CheckedOut = append(w.CheckedOut, path)
	return checkout.Added{}, nil
}

func (w *World) ProtectedBranches(_ string) []string {
	return w.Protected
}

func (w *World) Spelled(
	_ string,
	_ string,
	path string,
) (
	spelled string,
	err error,
) {
	return path, nil
}
