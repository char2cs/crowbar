package emblem_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/emblem"
	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
)

type exclusiveCase struct {
	name   string
	change func() emblem.IconChange
}

func (c exclusiveCase) run(t *testing.T) {
	w := importworld.NewWorld()
	w.Repo(t, "")
	err := newIconChanger(w).ChangeIcon(importworld.Space, importworld.RepoKey, c.change())
	RequireRefusal(t, err, "choose exactly one icon")
}

func TestIconChangeNeedsExactlyOneChoice(t *testing.T) {
	emoji := "🚀"
	tests := []exclusiveCase{
		{name: "nothing", change: func() emblem.IconChange { return emblem.IconChange{} }},
		{name: "an empty image", change: func() emblem.IconChange { return emblem.IconChange{Image: []byte{}} }},
		{
			name: "an icon and a source",
			change: func() emblem.IconChange {
				return emblem.IconChange{Icon: &emoji, Source: emblem.SourceForge}
			},
		},
		{
			name: "an image and an icon",
			change: func() emblem.IconChange {
				return emblem.IconChange{Icon: &emoji, Image: []byte("png")}
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
