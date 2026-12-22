package identity_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/identity"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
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

type testCheckCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheck(t *testing.T) {
	tests := []testCheckCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"wrong schema", func(m *document.Manifest) { m.Manifest = 2 }, "manifest"},
		{"bad id", func(m *document.Manifest) { m.ID = "Bad" }, "id"},
		{"missing name", func(m *document.Manifest) { m.Name = "" }, "name"},
		{"missing author", func(m *document.Manifest) { m.Author = "" }, "author"},
		{"bad version", func(m *document.Manifest) { m.Version = "x" }, "version"},
		{"multi-line description", func(m *document.Manifest) { m.Description = "a\nb" }, "description"},
		{"negative storage version", func(m *document.Manifest) { m.StorageVersion = -1 }, "storage-version"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := identity.Check(header(parsed))

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}

func header(
	parsed document.Manifest,
) identity.Header {
	return identity.Header{
		Manifest:       parsed.Manifest,
		ID:             parsed.ID,
		Name:           parsed.Name,
		Version:        parsed.Version,
		Author:         parsed.Author,
		Description:    parsed.Description,
		StorageVersion: parsed.StorageVersion,
	}
}
