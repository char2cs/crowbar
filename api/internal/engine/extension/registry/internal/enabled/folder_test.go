package enabled_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func owner() contribution.Entry {
	return contribution.Entry{ID: "alpha", Contributions: contribution.Set{
		Folders: contribution.Folders{Owner: true, Rename: "alpha.rename", Icon: "alpha.change-icon"},
		Actions: []contribution.Action{
			{ID: "alpha.retry", Surface: "row", Placement: "menu", Label: "Retry", On: "always", Retry: true},
			{ID: "alpha.discard", Surface: "row", Placement: "menu", Label: "Discard", On: "always", Hold: true, Opens: &contribution.Opens{Modal: "discard", OnClose: "alpha.discard-done"}},
			{ID: "alpha.detach", Surface: "row", Placement: "menu", Label: "Detach", On: "always"},
		},
		Handlers: []string{"alpha.discard-done", "alpha.rename", "alpha.change-icon"},
		Modals:   []contribution.Modal{{ID: "discard", Title: "Discard", Entry: "discard.html", Size: "small"}},
	}}
}

type testFolderActionsCase struct {
	name     string
	disabled bool
	id       domainextension.ID
	rename   string
	retry    string
	declared bool
}

func TestFolderActions(t *testing.T) {
	tests := []testFolderActionsCase{
		{"the actions an enabled owner declares", false, "alpha", "alpha.rename", "alpha.retry", true},
		{"a disabled owner", true, "alpha", "", "", false},
		{"an unknown owner", false, "other", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testFolderActionsCase) run(
	t *testing.T,
) {
	var entries []contribution.Entry
	if !tt.disabled {
		entries = append(entries, owner())
	}
	held := enabling(t, entries...)

	rename, renames := held.RenameAction(tt.id)
	retry, retries := held.RetryAction(tt.id)

	assert.Equal(t, []string{tt.rename, tt.retry}, []string{rename, retry})
	assert.Equal(t, []bool{tt.declared, tt.declared}, []bool{renames, retries})
}

type testHeldActionCase struct {
	name     string
	disabled bool
	owner    domainextension.ID
	action   string
	want     bool
}

func TestHeldAction(t *testing.T) {
	tests := []testHeldActionCase{
		{"a hold action", false, "alpha", "alpha.discard", true},
		{"the on-close action of an opening action", false, "alpha", "alpha.discard-done", true},
		{"a plain action", false, "alpha", "alpha.detach", false},
		{"an unknown action", false, "alpha", "alpha.nothing", false},
		{"a disabled extension", true, "alpha", "alpha.discard", false},
		{"an unknown owner", false, "other", "alpha.discard", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testHeldActionCase) run(
	t *testing.T,
) {
	var entries []contribution.Entry
	if !tt.disabled {
		entries = append(entries, owner())
	}

	assert.Equal(t, tt.want, enabling(t, entries...).HeldAction(tt.owner, tt.action))
}
