package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestSet_NamedLists(t *testing.T) {
	got, _ := read(t, edit{old: views, replacement: views + "\n  settings-page: ui/index.html#settings"})
	declared := got.Entry.Contributions

	assert.Equal(t, []string{"row.subtitle", "row.badges", "thread-header.chips", "thread.notices"}, declared.Decorations)
	assert.Len(t, declared.Handlers, 27)
	assert.Equal(t, []string{"new-thread.footer"}, declared.Slots)
	assert.Equal(t, []string{"move", "file-write"}, declared.Constraints)
	assert.Equal(t, "ui/index.html#settings", declared.SettingsPage)
}

func TestSet_Events(t *testing.T) {
	got, _ := read(t)

	assert.Equal(t, contribution.Events{
		Subscribe:   []string{"space.opened", "folder.deleted", "thread.created", "thread.opened", "thread.changed", "thread.moved", "fs.changed"},
		WatchIgnore: []string{".git/objects/**", ".git/logs/**"},
		Emit:        []string{"git.review-changed"},
	}, got.Entry.Contributions.Events)
}
