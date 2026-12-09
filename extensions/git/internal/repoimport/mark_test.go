package repoimport_test

import "testing"

type markCase struct {
	name     string
	setup    func(w *world)
	icon     string
	warnings int
}

func (c markCase) run(t *testing.T) {
	w := newWorld()
	c.setup(w)
	w.repo(t, "")
	if got := w.get(repoKey).Spec.Style.Icon; got != c.icon {
		t.Fatalf("icon = %q, want %q", got, c.icon)
	}
	if len(w.warnings) != c.warnings {
		t.Fatalf("warnings = %v", w.warnings)
	}
}

func TestMark(t *testing.T) {
	tests := []markCase{
		{name: "neither logo nor avatar", setup: func(_ *world) {}},
		{name: "the owner's avatar", setup: func(w *world) { w.owner = []byte("avatar") }, icon: "image:1"},
		{
			name:     "a logo that cannot be looked up falls back to the avatar",
			setup:    func(w *world) { w.statErr = errBoom; w.owner = []byte("avatar") },
			icon:     "image:1",
			warnings: 1,
		},
		{name: "a failing avatar", setup: func(w *world) { w.ownerErr = errBoom }, warnings: 1},
		{
			name:     "an image the engine refuses",
			setup:    func(w *world) { w.files["/work/app/logo.svg"] = []byte("svg"); w.putErr = errBoom },
			warnings: 1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
