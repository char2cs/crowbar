package stamp_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
)

type markCase struct {
	name     string
	setup    func(w *importworld.World)
	icon     string
	Warnings int
}

func (c markCase) run(t *testing.T) {
	w := importworld.NewWorld()
	c.setup(w)
	w.Repo(t, "")
	if got := w.Get(importworld.RepoKey).Spec.Style.Icon; got != c.icon {
		t.Fatalf("icon = %q, want %q", got, c.icon)
	}
	if len(w.Warnings) != c.Warnings {
		t.Fatalf("warnings = %v", w.Warnings)
	}
}

func TestMark(t *testing.T) {
	tests := []markCase{
		{name: "neither logo nor avatar", setup: func(_ *importworld.World) {}},
		{name: "the owner's avatar", setup: func(w *importworld.World) { w.Owner = []byte("avatar") }, icon: "image:1"},
		{
			name:     "a logo that cannot be looked up falls back to the avatar",
			setup:    func(w *importworld.World) { w.StatErr = w.Boom; w.Owner = []byte("avatar") },
			icon:     "image:1",
			Warnings: 1,
		},
		{name: "a failing avatar", setup: func(w *importworld.World) { w.OwnerErr = w.Boom }, Warnings: 1},
		{
			name:     "an image the engine refuses",
			setup:    func(w *importworld.World) { w.Files["/work/app/logo.svg"] = []byte("svg"); w.PutErr = w.Boom },
			Warnings: 1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
