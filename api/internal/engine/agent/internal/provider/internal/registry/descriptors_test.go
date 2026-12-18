package registry_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/offer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/registry"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	malformedDescriptor  = "id: x\nruntime: {\n"
	incompleteDescriptor = "id: claude\nspawn: {cmd: \"true\", interactive_required: true}\n"
)

func renamedClaude(
	t *testing.T,
	id string,
) []byte {
	t.Helper()
	source, ok := descriptor.New("").EmbeddedSource("claude")
	require.True(t, ok)
	return []byte(strings.Replace(string(source.Raw), "id: claude", "id: "+id, 1))
}

func writeOverride(
	t *testing.T,
	home string,
	id string,
	raw string,
) {
	t.Helper()
	dir := filepath.Join(home, "descriptors")
	require.NoError(t, os.MkdirAll(dir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, id+".yaml"), []byte(raw), 0o600))
}

func TestDescriptorsInstall_WritesTheDescriptorPrivately(t *testing.T) {
	tests := []string{"mine", "my-2_x"}
	for _, id := range tests {
		t.Run(id, func(t *testing.T) {
			home := t.TempDir()

			got, err := registry.NewDescriptors(descriptor.New(home)).Install(t.Context(), renamedClaude(t, id))

			require.NoError(t, err)
			require.Equal(t, id, got)
			info, statErr := os.Stat(filepath.Join(home, "descriptors", id+".yaml"))
			require.NoError(t, statErr)
			require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
		})
	}
}

func TestDescriptorsInstall_Rejects(t *testing.T) {
	tests := []struct {
		name     string
		id       string
		raw      string
		wantCode problem.Code
	}{
		{name: "duplicate of a shipped id", id: "claude", wantCode: problem.InvalidArgument},
		{name: "uppercase id", id: "Mine", wantCode: problem.Unprocessable},
		{name: "leading digit", id: "1mine", wantCode: problem.Unprocessable},
		{name: "malformed", id: "x", raw: malformedDescriptor, wantCode: problem.Unprocessable},
		{name: "incomplete descriptor of a shipped id", id: "claude", raw: incompleteDescriptor, wantCode: problem.Unprocessable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			raw := rawFor(t, tt.raw, tt.id)

			_, err := registry.NewDescriptors(descriptor.New(home)).Install(t.Context(), raw)

			require.Equal(t, tt.wantCode, codeOf(err))
			require.NoFileExists(t, filepath.Join(home, "descriptors", tt.id+".yaml"))
		})
	}
}

func rawFor(
	t *testing.T,
	raw string,
	id string,
) []byte {
	t.Helper()
	if raw != "" {
		return []byte(raw)
	}
	return renamedClaude(t, id)
}

func TestDescriptorsInstall_RejectsASecondInstallOfTheSameID(t *testing.T) {
	descriptors := registry.NewDescriptors(descriptor.New(t.TempDir()))
	raw := renamedClaude(t, "mine")
	_, err := descriptors.Install(t.Context(), raw)
	require.NoError(t, err)

	_, err = descriptors.Install(t.Context(), raw)

	require.ErrorIs(t, err, registry.ErrExists)
}

func TestDescriptorsInstall_NeedsAHome(t *testing.T) {
	_, err := registry.NewDescriptors(descriptor.New("")).Install(t.Context(), renamedClaude(t, "mine"))

	require.Equal(t, problem.Unprocessable, codeOf(err))
}

func TestDescriptorsReports_IncludeInstalledDescriptors(t *testing.T) {
	descriptors := registry.NewDescriptors(descriptor.New(t.TempDir()))
	_, err := descriptors.Install(t.Context(), renamedClaude(t, "mine"))
	require.NoError(t, err)

	reports, err := descriptors.Reports(t.Context())

	require.NoError(t, err)
	var ids []string
	for _, report := range reports {
		ids = append(ids, report.ID)
	}
	require.Contains(t, ids, "mine")
	require.Contains(t, ids, "claude")
}

func TestDescriptorsBlocked(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		wantBlocked bool
	}{
		{name: "a broken override of a shipped descriptor falls back", id: "claude"},
		{name: "a broken custom descriptor is blocked", id: "custom", wantBlocked: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			writeOverride(t, home, tt.id, "id: "+tt.id+"\nruntime: [unterminated\n")

			blocked, err := registry.NewDescriptors(descriptor.New(home)).Blocked(t.Context())

			require.NoError(t, err)
			require.Equal(t, tt.wantBlocked, blocked[tt.id] != nil)
		})
	}
}

func TestDescriptorsBlocked_NamesTheFirstError(t *testing.T) {
	home := t.TempDir()
	writeOverride(t, home, "custom", "id: custom\nruntime: [unterminated\n")

	blocked, err := registry.NewDescriptors(descriptor.New(home)).Blocked(t.Context())

	require.NoError(t, err)
	require.ErrorIs(t, blocked["custom"], registry.ErrBlocked)
	require.ErrorContains(t, blocked["custom"], "line ")
}

func codeOf(err error) problem.Code {
	if err == nil {
		return ""
	}
	return problem.CodeOf(err)
}

var _ choice.Catalog = (*offer.Offers)(nil)
