package check_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
)

func TestRequireFile(t *testing.T) {
	parsed := valid(t)

	require.NoError(t, check.RequireFile(listing(parsed), "k", "extension.wasm"))
	requireRejected(t, check.RequireFile(listing(parsed), "k", "missing"), "k")
}

type testRequireEntryCase struct {
	name  string
	ui    string
	entry string
	key   string
}

func TestRequireEntry(t *testing.T) {
	tests := []testRequireEntryCase{
		{"an entry under ui", "ui/", "ui/index.html#review", ""},
		{"no ui declared", "", "ui/index.html", "k"},
		{"an entry outside ui", "ui/", "other/index.html", "k"},
		{"an entry that is not listed", "ui/", "ui/missing.html", "k"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testRequireEntryCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	parsed.UI = tt.ui

	err := check.RequireEntry(listing(parsed), "k", tt.entry)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}

func TestRequireIcon(t *testing.T) {
	listing := check.Listing{Files: map[string]string{"ui/a.svg": ""}}
	tests := []struct {
		name string
		icon string
		fail bool
	}{
		{name: "a name of Crowbar's set", icon: "star"},
		{name: "a packed drawing", icon: "ui/a.svg"},
		{name: "a drawing not packed", icon: "ui/b.svg", fail: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := check.RequireIcon(listing, "k", tt.icon)

			assert.Equal(t, tt.fail, err != nil)
		})
	}
}
