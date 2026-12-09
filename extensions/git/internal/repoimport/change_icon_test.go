package repoimport_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
)

type iconCase struct {
	name   string
	setup  func(w *world)
	change func() repoimport.IconChange
	icon   string
}

func (c iconCase) run(t *testing.T) {
	w := newWorld()
	w.repo(t, "")
	c.setup(w)
	if err := w.service().ChangeIcon(space, repoKey, c.change()); err != nil {
		t.Fatalf("err = %v", err)
	}
	if got := w.get(repoKey).Spec.Style.Icon; got != c.icon {
		t.Fatalf("icon = %q, want %q", got, c.icon)
	}
}

func TestChangeIcon(t *testing.T) {
	emoji := "🚀"
	cleared := ""
	tests := []iconCase{
		{
			name:   "built-in or emoji",
			setup:  func(_ *world) {},
			change: func() repoimport.IconChange { return repoimport.IconChange{Icon: &emoji} },
			icon:   "🚀",
		},
		{
			name:   "reset to the letter tile",
			setup:  func(_ *world) {},
			change: func() repoimport.IconChange { return repoimport.IconChange{Icon: &cleared} },
			icon:   "",
		},
		{
			name:   "an uploaded image",
			setup:  func(_ *world) {},
			change: func() repoimport.IconChange { return repoimport.IconChange{Image: []byte("png")} },
			icon:   "image:1",
		},
		{
			name:   "the forge avatar",
			setup:  func(w *world) { w.owner = []byte("avatar") },
			change: func() repoimport.IconChange { return repoimport.IconChange{Source: repoimport.SourceForge} },
			icon:   "image:1",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

type iconFailure struct {
	name   string
	setup  func(w *world)
	change repoimport.IconChange
	reason string
}

func (c iconFailure) run(t *testing.T) {
	w := newWorld()
	w.repo(t, "")
	c.setup(w)
	err := w.service().ChangeIcon(space, repoKey, c.change)
	if c.reason != "" {
		requireRefusal(t, err, c.reason)
		return
	}
	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v", err)
	}
}

func TestChangeIconFailures(t *testing.T) {
	tests := []iconFailure{
		{
			name:   "no forge avatar",
			setup:  func(_ *world) {},
			change: repoimport.IconChange{Source: repoimport.SourceForge},
			reason: "no avatar found for this repository",
		},
		{
			name:   "a failing forge avatar",
			setup:  func(w *world) { w.ownerErr = errBoom },
			change: repoimport.IconChange{Source: repoimport.SourceForge},
		},
		{
			name:   "an image the engine refuses",
			setup:  func(w *world) { w.putErr = errBoom },
			change: repoimport.IconChange{Image: []byte("png")},
		},
		{
			name:   "an unknown source",
			setup:  func(_ *world) {},
			change: repoimport.IconChange{Source: "gitlab"},
			reason: "unknown icon source",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
