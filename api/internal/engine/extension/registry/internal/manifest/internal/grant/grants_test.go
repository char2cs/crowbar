package grant_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func valid(t *testing.T) document.Manifest {
	t.Helper()
	raw, err := os.ReadFile("../../testdata/git.yaml")
	require.NoError(t, err)
	var parsed document.Manifest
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

func TestCheck(t *testing.T) {
	tests := []struct {
		name   string
		change func(*document.Manifest)
		key    string
	}{
		{"valid", func(*document.Manifest) {}, ""},
		{"bad template name", func(m *document.Manifest) { m.Grants.Process["a b"] = m.Grants.Process["git"] }, "process"},
		{"program that is a path", func(m *document.Manifest) { m.Grants.Process["git"] = document.ProcessTemplate{Program: "/bin/git"} }, "process.git.program"},
		{"empty deny arg", func(m *document.Manifest) {
			m.Grants.Process["git"] = document.ProcessTemplate{Program: "git", DenyArgs: []string{""}}
		}, "deny-args"},
		{"config without a value", func(m *document.Manifest) {
			m.Grants.Process["git"] = document.ProcessTemplate{Program: "git", AllowConfig: []string{"core"}}
		}, "allow-config"},
		{"bad env name", func(m *document.Manifest) {
			m.Grants.Process["git"] = document.ProcessTemplate{Program: "git", Env: []string{"A B"}}
		}, "env"},
		{"repeated env name", func(m *document.Manifest) {
			m.Grants.Process["git"] = document.ProcessTemplate{Program: "git", Env: []string{"A", "A"}}
		}, "env"},
		{"empty net list", func(m *document.Manifest) { m.Grants.Net = []string{} }, "grants.net"},
		{"bad host", func(m *document.Manifest) { m.Grants.Net = []string{"a b"} }, "grants.net"},
		{"repeated host", func(m *document.Manifest) { m.Grants.Net = []string{"a.com", "a.com"} }, "grants.net"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed := valid(t)
			tt.change(&parsed)

			err := grant.Check(parsed)

			if tt.key == "" {
				require.NoError(t, err)
				return
			}
			requireRejected(t, err, tt.key)
		})
	}
}
