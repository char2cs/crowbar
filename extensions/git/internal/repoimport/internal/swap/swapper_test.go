package swap_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/emblem"
	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
)

type iconCase struct {
	name   string
	setup  func(w *importworld.World)
	change func() emblem.IconChange
	icon   string
}

func (c iconCase) run(t *testing.T) {
	w := importworld.NewWorld()
	w.Repo(t, "")
	c.setup(w)
	if err := newIconChanger(w).ChangeIcon(importworld.Space, importworld.RepoKey, c.change()); err != nil {
		t.Fatalf("err = %v", err)
	}
	if got := w.Get(importworld.RepoKey).Spec.Style.Icon; got != c.icon {
		t.Fatalf("icon = %q, want %q", got, c.icon)
	}
}

func TestChangeIcon(t *testing.T) {
	emoji := "🚀"
	cleared := ""
	tests := []iconCase{
		{
			name:   "built-in or emoji",
			setup:  func(_ *importworld.World) {},
			change: func() emblem.IconChange { return emblem.IconChange{Icon: &emoji} },
			icon:   "🚀",
		},
		{
			name:   "reset to the letter tile",
			setup:  func(_ *importworld.World) {},
			change: func() emblem.IconChange { return emblem.IconChange{Icon: &cleared} },
			icon:   "",
		},
		{
			name:   "an uploaded image",
			setup:  func(_ *importworld.World) {},
			change: func() emblem.IconChange { return emblem.IconChange{Image: []byte("png")} },
			icon:   "image:1",
		},
		{
			name:   "the forge avatar",
			setup:  func(w *importworld.World) { w.Owner = []byte("avatar") },
			change: func() emblem.IconChange { return emblem.IconChange{Source: emblem.SourceForge} },
			icon:   "image:1",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

type iconFailure struct {
	name   string
	setup  func(w *importworld.World)
	change emblem.IconChange
	reason string
}

func (c iconFailure) run(t *testing.T) {
	w := importworld.NewWorld()
	w.Repo(t, "")
	c.setup(w)
	err := newIconChanger(w).ChangeIcon(importworld.Space, importworld.RepoKey, c.change)
	if c.reason != "" {
		RequireRefusal(t, err, c.reason)
		return
	}
	if !errors.Is(err, w.Boom) {
		t.Fatalf("err = %v", err)
	}
}

func TestChangeIconFailures(t *testing.T) {
	tests := []iconFailure{
		{
			name:   "no forge avatar",
			setup:  func(_ *importworld.World) {},
			change: emblem.IconChange{Source: emblem.SourceForge},
			reason: "no avatar found for this repository",
		},
		{
			name:   "a failing forge avatar",
			setup:  func(w *importworld.World) { w.OwnerErr = w.Boom },
			change: emblem.IconChange{Source: emblem.SourceForge},
		},
		{
			name:   "an image the engine refuses",
			setup:  func(w *importworld.World) { w.PutErr = w.Boom },
			change: emblem.IconChange{Image: []byte("png")},
		},
		{
			name:   "an unknown source",
			setup:  func(_ *importworld.World) {},
			change: emblem.IconChange{Source: "gitlab"},
			reason: "unknown icon source",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
