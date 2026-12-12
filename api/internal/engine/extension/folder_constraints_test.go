package extension_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/document"
	"github.com/char2cs/crowbar/api/internal/app/access/file"
	"github.com/char2cs/crowbar/api/internal/app/access/search"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

var (
	_ file.Constraints     = (*extension.FolderConstraints)(nil)
	_ search.Constraints   = (*extension.FolderConstraints)(nil)
	_ document.Constraints = (*extension.FolderConstraints)(nil)
)

func TestFolderConstraintsConstraints(t *testing.T) {
	stored := extension.ConstraintRecord{
		Extension: demoID.String(),
		Folders:   []byte(`{"folder-1":[{"on":"file-write","effect":"deny","reason":"locked"}]}`),
	}
	tests := []struct {
		name   string
		folder string
		want   []domain.ConstraintRule
	}{
		{"a folder with a stored rule", "folder-1", []domain.ConstraintRule{{On: "file-write", Effect: "deny", Reason: "locked"}}},
		{"a folder without rules", "folder-2", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			require.NoError(t, r.rules.Save(t.Context(), stored))

			got, err := extension.NewFolderConstraints(r.ext).Constraints(t.Context(), demoID.String(), tt.folder)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
