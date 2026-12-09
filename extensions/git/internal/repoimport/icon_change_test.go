package repoimport_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
)

type exclusiveCase struct {
	name   string
	change func() repoimport.IconChange
}

func (c exclusiveCase) run(t *testing.T) {
	w := newWorld()
	w.repo(t, "")
	err := w.service().ChangeIcon(space, repoKey, c.change())
	requireRefusal(t, err, "choose exactly one icon")
}

func TestIconChangeNeedsExactlyOneChoice(t *testing.T) {
	emoji := "🚀"
	tests := []exclusiveCase{
		{name: "nothing", change: func() repoimport.IconChange { return repoimport.IconChange{} }},
		{name: "an empty image", change: func() repoimport.IconChange { return repoimport.IconChange{Image: []byte{}} }},
		{
			name: "an icon and a source",
			change: func() repoimport.IconChange {
				return repoimport.IconChange{Icon: &emoji, Source: repoimport.SourceForge}
			},
		},
		{
			name: "an image and an icon",
			change: func() repoimport.IconChange {
				return repoimport.IconChange{Icon: &emoji, Image: []byte("png")}
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
