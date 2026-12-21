package check_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
)

type testGrantsCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestGrants(t *testing.T) {
	tests := []testGrantsCase{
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
		t.Run(tt.name, tt.run)
	}
}

func (tt testGrantsCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := check.Grants(parsed)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
