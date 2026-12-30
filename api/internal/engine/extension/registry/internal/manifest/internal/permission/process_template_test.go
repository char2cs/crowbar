package permission_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/permission"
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
		{"bad template name", func(m *document.Manifest) { m.Grants.Process["a b"] = m.Grants.Process["git"] }, "process"},
		{"program that is a path", func(m *document.Manifest) { m.Grants.Process["git"] = permission.ProcessTemplate{Program: "/bin/git"} }, "process.git.program"},
		{"empty deny arg", func(m *document.Manifest) {
			m.Grants.Process["git"] = permission.ProcessTemplate{Program: "git", DenyArgs: []string{""}}
		}, "deny-args"},
		{"config without a value", func(m *document.Manifest) {
			m.Grants.Process["git"] = permission.ProcessTemplate{Program: "git", AllowConfig: []string{"core"}}
		}, "allow-config"},
		{"bad env name", func(m *document.Manifest) {
			m.Grants.Process["git"] = permission.ProcessTemplate{Program: "git", Env: []string{"A B"}}
		}, "env"},
		{"repeated env name", func(m *document.Manifest) {
			m.Grants.Process["git"] = permission.ProcessTemplate{Program: "git", Env: []string{"A", "A"}}
		}, "env"},
		{"template called *", func(m *document.Manifest) { m.Grants.Process["*"] = m.Grants.Process["git"] }, "process"},
		{"every host as a list", func(m *document.Manifest) { m.Grants.Net = []string{"*"} }, "grants.net"},
		{"empty net list", func(m *document.Manifest) { m.Grants.Net = []string{} }, "grants.net"},
		{"bad host", func(m *document.Manifest) { m.Grants.Net = []string{"a b"} }, "grants.net"},
		{"repeated host", func(m *document.Manifest) { m.Grants.Net = []string{"a.com", "a.com"} }, "grants.net"},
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

	err := permission.Check(parsed.Grants)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
