package stamp_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/fixture/rootfix"
)

type markCase struct {
	name     string
	setup    func(w *rootfix.World)
	icon     string
	Warnings int
}

func (c markCase) run(t *testing.T) {
	w := rootfix.NewWorld()
	c.setup(w)
	w.Repo(t, "")
	if got := w.Get(rootfix.RepoKey).Spec.Style.Icon; got != c.icon {
		t.Fatalf("icon = %q, want %q", got, c.icon)
	}
	if len(w.Warnings) != c.Warnings {
		t.Fatalf("warnings = %v", w.Warnings)
	}
}

func TestMark(t *testing.T) {
	tests := []markCase{
		{name: "neither logo nor avatar", setup: func(_ *rootfix.World) {}},
		{name: "the owner's avatar", setup: func(w *rootfix.World) { w.Owner = []byte("avatar") }, icon: "image:1"},
		{
			name:     "a logo that cannot be looked up falls back to the avatar",
			setup:    func(w *rootfix.World) { w.StatErr = rootfix.ErrBoom; w.Owner = []byte("avatar") },
			icon:     "image:1",
			Warnings: 1,
		},
		{name: "a failing avatar", setup: func(w *rootfix.World) { w.OwnerErr = rootfix.ErrBoom }, Warnings: 1},
		{
			name:     "an image the engine refuses",
			setup:    func(w *rootfix.World) { w.Files["/work/app/logo.svg"] = []byte("svg"); w.PutErr = rootfix.ErrBoom },
			Warnings: 1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
