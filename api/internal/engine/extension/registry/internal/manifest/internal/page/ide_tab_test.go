package page_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/page"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/visibility"
)

func valid(
	t *testing.T,
) (
	parsed document.Manifest,
) {
	t.Helper()
	raw, err := os.ReadFile("../../testdata/git.yaml")
	require.NoError(t, err)
	require.NoError(t, yaml.Unmarshal(raw, &parsed))
	return parsed
}

func requireRejected(
	t *testing.T,
	err error,
	key string,
) {
	t.Helper()
	var bad refuse.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Contains(t, bad.Key, key)
}

func listing(
	parsed document.Manifest,
) check.Listing {
	return check.Listing{UI: parsed.UI, Files: parsed.Files}
}

type testCheckTabsCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckTabs(t *testing.T) {
	tests := []testCheckTabsCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"tab without a title", func(m *document.Manifest) { m.Contributes.IDETabs[0].Title = "" }, "ide-tabs[0].title"},
		{"tab with a bad when", func(m *document.Manifest) { m.Contributes.IDETabs[0].When = visibility.List{"never"} }, "ide-tabs[0].when"},
		{"tab entry outside ui", func(m *document.Manifest) { m.Contributes.IDETabs[0].Entry = "other/x.html" }, "ide-tabs[0].entry"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckTabsCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := page.CheckTabs(listing(parsed), parsed.Contributes.IDETabs)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}

func TestTabIDs(t *testing.T) {
	assert.Equal(t, []string{"t"}, page.TabIDs([]page.IDETab{{ID: "t"}}))
}
