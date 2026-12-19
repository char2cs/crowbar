package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/internal/spy"
)

func TestEntryViewCarriesSettingsAndTheSettingsPage(t *testing.T) {
	t.Parallel()
	rich := spy.NewRig(&spy.FakeLife{}).Reads.Contributions().Extensions[1]

	assert.Equal(t, model.ContributionSetting{
		Key: "rich.on", Section: "S", Title: "On", Description: "d", Type: "boolean", Default: true, Scope: "global",
	}, rich.Settings[0])
	assert.Equal(t, "ui/index.html#settings", rich.SettingsPage)
}
