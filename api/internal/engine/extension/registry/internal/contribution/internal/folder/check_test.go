package folder_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/folder"
)

func TestCheck(t *testing.T) {
	source := folder.IconSource{ID: "s", Label: "S", Icon: "i"}
	tests := []struct {
		name    string
		folders folder.Contribution
		bad     bool
	}{
		{"no sources", folder.Contribution{}, false},
		{"a source", folder.Contribution{IconSources: []folder.IconSource{source}}, false},
		{"a source without a label", folder.Contribution{IconSources: []folder.IconSource{{ID: "s", Icon: "i"}}}, true},
		{"a repeated source", folder.Contribution{IconSources: []folder.IconSource{source, source}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := folder.Check(tt.folders)

			if tt.bad {
				require.ErrorIs(t, err, check.ErrRejected)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestCheckRefs(t *testing.T) {
	tests := []struct {
		name    string
		folders folder.Contribution
		bad     bool
	}{
		{"nothing referenced", folder.Contribution{}, false},
		{"declared references", folder.Contribution{Rename: "a.rename", Icon: "a.icon", Remove: "a.remove"}, false},
		{"undeclared rename", folder.Contribution{Rename: "a.other"}, true},
		{"undeclared icon", folder.Contribution{Icon: "a.other"}, true},
		{"undeclared remove", folder.Contribution{Remove: "a.other"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := folder.CheckRefs(tt.folders, []string{"a.rename", "a.icon", "a.remove"})

			if tt.bad {
				require.ErrorIs(t, err, check.ErrRejected)
				return
			}
			require.NoError(t, err)
		})
	}
}
