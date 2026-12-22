package trigger_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/trigger"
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

type testCheckEventsCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckEvents(t *testing.T) {
	tests := []testCheckEventsCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"empty subscribe entry", func(m *document.Manifest) { m.Events.Subscribe = []string{" "} }, "events.subscribe"},
		{"the internal placement fact", func(m *document.Manifest) { m.Events.Subscribe = []string{"thread.placed"} }, "events.subscribe"},
		{"repeated watch-ignore", func(m *document.Manifest) { m.Events.WatchIgnore = []string{"a", "a"} }, "events.watch-ignore"},
		{"emit outside the namespace", func(m *document.Manifest) { m.Events.Emit = []string{"other.changed"} }, "events.emit"},
		{"repeated emit", func(m *document.Manifest) { m.Events.Emit = []string{"git.a", "git.a"} }, "events.emit"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckEventsCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := trigger.CheckEvents(parsed.ID, listing(parsed), parsed.Events)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
