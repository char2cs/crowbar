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

func TestFolderActions(t *testing.T) {
	tests := []struct {
		name     string
		disabled bool
		id       domainextension.ID
		rename   string
		icon     string
		retry    string
		declared bool
	}{
		{"the actions an enabled owner declares", false, "alpha", "alpha.rename", "alpha.change-icon", "alpha.retry", true},
		{"a disabled owner", true, "alpha", "", "", "", false},
		{"an unknown owner", false, "other", "", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var entries []contribution.Entry
			if !tt.disabled {
				entries = append(entries, owner())
			}
			held := enabling(t, entries...)

			rename, renames := held.RenameAction(tt.id)
			icon, icons := held.IconAction(tt.id)
			retry, retries := held.RetryAction(tt.id)

			assert.Equal(t, []string{tt.rename, tt.icon, tt.retry}, []string{rename, icon, retry})
			assert.Equal(t, []bool{tt.declared, tt.declared, tt.declared}, []bool{renames, icons, retries})
		})
	}
}

func TestHeldAction(t *testing.T) {
	tests := []struct {
		name     string
		disabled bool
		owner    domainextension.ID
		action   string
		want     bool
	}{
		{"a hold action", false, "alpha", "alpha.discard", true},
		{"the on-close action of an opening action", false, "alpha", "alpha.discard-done", true},
		{"a plain action", false, "alpha", "alpha.detach", false},
		{"an unknown action", false, "alpha", "alpha.nothing", false},
		{"a disabled extension", true, "alpha", "alpha.discard", false},
		{"an unknown owner", false, "other", "alpha.discard", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var entries []contribution.Entry
			if !tt.disabled {
				entries = append(entries, owner())
			}

			assert.Equal(t, tt.want, enabling(t, entries...).HeldAction(tt.owner, tt.action))
		})
	}
}
