package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/contributioncatalog"
	"github.com/char2cs/crowbar/api/internal/app/model/contributionview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
)

func TestEntryViewCarriesSettingsAndTheSettingsPage(t *testing.T) {
	t.Parallel()
	rich := contribution.New(fakeSource{}, fakeSource{}).Contributions().Extensions[1]

	assert.Equal(t, contributionview.Setting{
		Key: "rich.on", Section: "S", Title: "On", Description: "d", Type: "boolean", Default: true, Scope: "global",
	}, rich.Settings[0])
	assert.Equal(t, "ui/index.html#settings", rich.SettingsPage)
}

func TestEntryViewCarriesTheSidebarPanels(t *testing.T) {
	t.Parallel()
	rich := contribution.New(fakeSource{}, fakeSource{}).Contributions().Extensions[1]

	assert.Equal(t, []contributioncatalog.Sidebar{{ID: "changes", Title: "Changes", Icon: "i", Entry: "e"}}, rich.Sidebars)
}
