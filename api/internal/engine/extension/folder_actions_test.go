package extension_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	foldericon "github.com/char2cs/crowbar/api/internal/app/usecase/folder/icon"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

var (
	_ structure.RenameExtensions = (*extension.Extension)(nil)
	_ structure.RetryExtensions  = (*extension.Extension)(nil)
	_ structure.MoveExtensions   = (*extension.Extension)(nil)
	_ structure.ReadExtensions   = (*extension.Extension)(nil)
	_ structure.CreateExtensions = (*extension.Extension)(nil)
	_ structure.DueExtensions    = (*extension.Extension)(nil)
	_ foldericon.IconExtensions  = (*extension.Extension)(nil)
)

const owningContributions = `  slots: [new-thread.footer]
  folders: { owner: true, rename: demo.rename, icon: demo.icon, remove: demo.remove }
  handlers: [demo.rename, demo.icon, demo.remove]
  actions:
    - { id: demo.retry, surface: row, placement: hover, icon: arrow-clockwise, label: Retry, on: stated, retry: true }
    - { id: demo.discard, surface: row, placement: hover, icon: x, label: Discard, on: stated, hold: true }
`

func owning(
	manifest string,
) string {
	return strings.Replace(manifest, "  slots: [new-thread.footer]\n", owningContributions, 1)
}

func (r *rig) turnOnEdited(
	t *testing.T,
	edit func(manifest string) string,
) {
	t.Helper()
	_, err := r.ext.Install(t.Context(), packageAt(t, demoVersion, edit))
	require.NoError(t, err)
	require.NoError(t, r.ext.Enable(t.Context(), demoID))
}

type folderActionsCase struct {
	name     string
	edit     func(manifest string) string
	rename   string
	icon     string
	retry    string
	declared bool
	held     bool
}

func TestFolderActions(t *testing.T) {
	tests := []folderActionsCase{
		{name: "an owner declaring the folder actions", edit: owning, rename: "demo.rename", icon: "demo.icon", retry: "demo.retry", declared: true, held: true},
		{name: "an extension declaring none", edit: identity},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c folderActionsCase) check(t *testing.T) {
	r := newRig(t)
	r.turnOnEdited(t, c.edit)

	rename, renames := r.ext.RenameAction(demoID)
	icon, icons := r.ext.IconAction(demoID)
	retry, retries := r.ext.RetryAction(demoID)

	assert.Equal(t, []string{c.rename, c.icon, c.retry}, []string{rename, icon, retry})
	assert.Equal(t, []bool{c.declared, c.declared, c.declared}, []bool{renames, icons, retries})
	assert.Equal(t, c.held, r.ext.HeldAction(demoID, "demo.discard"))
	assert.False(t, r.ext.HeldAction(demoID, "demo.retry"))
}
