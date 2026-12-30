package set_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/modal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/set"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

type testCheckCase struct {
	name   string
	change func(*set.Contributions)
	bad    bool
}

func TestCheck(t *testing.T) {
	tests := []testCheckCase{
		{"valid", func(*set.Contributions) {}, false},
		{"unknown folder reference", func(s *set.Contributions) { s.Folders = folder.Contribution{Rename: "nothing"} }, true},
		{"repeated modal", func(s *set.Contributions) {
			item := modal.Declaration{ID: "m", Title: "M", Entry: "m.html", Size: "small"}
			s.Modals = []modal.Declaration{item, item}
		}, true},
		{"unknown decoration", func(s *set.Contributions) { s.Decorations = []string{"row.nothing"} }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestCheckAcceptsTheManifestOfTheRFC(t *testing.T) {
	data, err := os.ReadFile("../../../manifest/testdata/workflow.yaml")
	require.NoError(t, err)
	parsed, err := manifest.Parse(data)
	require.NoError(t, err)

	require.NoError(t, set.Check(set.From(parsed)))
}

func (tt testCheckCase) run(
	t *testing.T,
) {
	declared := set.From(gitManifest(t))
	tt.change(&declared)

	err := set.Check(declared)

	if tt.bad {
		require.ErrorIs(t, err, check.ErrRejected)
		return
	}
	require.NoError(t, err)
}
