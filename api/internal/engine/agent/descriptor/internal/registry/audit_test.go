package registry_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestRegistryValidateAll(t *testing.T) {
	home := t.TempDir()
	writeOverride(t, home, "hermes", "id: hermes\nruntime: [unterminated\n")
	reports, err := descriptor.New(home).ValidateAll()
	require.NoError(t, err)
	require.Len(t, reports, 3)
	byID := map[string]descriptor.Report{}
	for _, report := range reports {
		byID[report.ID] = report
	}
	require.False(t, byID["hermes"].OK())
	require.True(t, byID["hermes"].FellBack)
	require.Equal(t, filepath.Join(home, "descriptors", "hermes.yaml"), byID["hermes"].Source)
	require.Empty(t, byID["codex"].Source)
}

func TestRegistryReport(t *testing.T) {
	registry := descriptor.New("")
	shipped, found := registry.EmbeddedSource("claude")
	require.True(t, found)
	tests := []struct {
		name   string
		raw    string
		wantOK bool
		rules  []string
	}{
		{"shipped descriptor", string(shipped.Raw), true, nil},
		{"yaml syntax", invalidOverride, false, []string{"yaml.syntax"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			report := registry.Report([]byte(tc.raw))
			require.Equal(t, tc.wantOK, report.OK())
			require.Equal(t, tc.rules, ruleNames(report))
		})
	}
}

func TestRegistryConform_StopsAtStaticFindings(t *testing.T) {
	report := descriptor.New("").Conform(context.Background(), nil, []byte(invalidOverride), descriptor.LiveOptions{})
	require.False(t, report.OK())
	require.Len(t, report.Steps, 1)
}

func TestRegistryOverridePath(t *testing.T) {
	tests := []struct {
		name string
		home string
		want string
	}{
		{"no home", "", ""},
		{"home", "/h", filepath.Join("/h", "descriptors", "claude.yaml")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, descriptor.New(tc.home).OverridePath("claude"))
		})
	}
}

func TestRegistryModelManifest(t *testing.T) {
	require.NotEmpty(t, descriptor.New("").ModelManifest())
}

func ruleNames(report descriptor.Report) (names []string) {
	for _, finding := range report.Findings {
		names = append(names, finding.Rule)
	}
	return names
}

func healthy(
	t *testing.T,
	registry descriptor.Registry,
	id string,
) bool {
	t.Helper()
	reports, err := registry.ValidateAll()
	require.NoError(t, err)
	for _, report := range reports {
		if report.ID == id {
			return report.OK()
		}
	}
	require.Fail(t, "no report for "+id)
	return false
}

func TestRegistryValidateAll_ReportsAFileAsItIsNow(t *testing.T) {
	home := t.TempDir()
	registry := descriptor.New(home)
	writeOverride(t, home, "custom", renamedClaude(t, "custom"))
	require.True(t, healthy(t, registry, "custom"))
	require.True(t, healthy(t, registry, "custom"))

	writeOverride(t, home, "custom", "id: custom\nruntime: [unterminated\n")

	require.False(t, healthy(t, registry, "custom"))
}
