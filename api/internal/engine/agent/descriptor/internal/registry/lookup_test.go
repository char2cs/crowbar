package registry_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	invalidOverride   = "id: claude\nruntime: [unterminated\n"
	malformedOverride = "id: custom\nruntime: {\n"
)

func writeOverride(
	t *testing.T,
	homeDir string,
	id string,
	raw string,
) {
	t.Helper()
	dir := filepath.Join(homeDir, "descriptors")
	require.NoError(t, os.MkdirAll(dir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, id+".yaml"), []byte(raw), 0o600))
}

func renamedClaude(
	t *testing.T,
	id string,
) string {
	t.Helper()
	source, ok := descriptor.New("").EmbeddedSource("claude")
	require.True(t, ok)
	raw := strings.Replace(string(source.Raw), "display_name:", "display_name: Renamed #", 1)
	return strings.Replace(raw, "id: claude", "id: "+id, 1)
}

func idsOf(list []*descriptor.Descriptor) (ids []string) {
	for _, d := range list {
		ids = append(ids, d.ID)
	}
	return ids
}

func TestRegistryGet_ResolvesTheEmbeddedDescriptor(t *testing.T) {
	for _, id := range []string{"claude", "codex", "hermes"} {
		d, err := descriptor.New("").Get(context.Background(), id, nil)
		require.NoError(t, err)
		require.Equal(t, id, d.ID)
	}
}

func TestRegistryGet_RejectsUnknownAndUnsafeIDs(t *testing.T) {
	for _, id := range []string{"", "nope", "../claude", "a/b", `a\b`, ".."} {
		_, err := descriptor.New(t.TempDir()).Get(context.Background(), id, nil)
		require.ErrorIs(t, err, descriptor.ErrUnknown, id)
		require.Equal(t, problem.Problem{
			Code: problem.AgentNotStarted, Message: "This agent was removed. Add it again to continue.",
		}, problem.Of(err), id)
	}
}

func TestRegistryGet_ReturnsAContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := descriptor.New("").Get(ctx, "claude", nil)
	require.ErrorIs(t, err, context.Canceled)
}

func TestRegistryGet_OverrideWinsWhenAccepted(t *testing.T) {
	home := t.TempDir()
	writeOverride(t, home, "claude", renamedClaude(t, "claude"))
	tests := []struct {
		name        string
		accept      func([]byte) bool
		wantRenamed bool
	}{
		{"no callback", nil, true},
		{"accepted", func([]byte) bool { return true }, true},
		{"rejected falls back to embedded", func([]byte) bool { return false }, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d, err := descriptor.New(home).Get(context.Background(), "claude", tc.accept)
			require.NoError(t, err)
			require.Equal(t, tc.wantRenamed, strings.Contains(d.DisplayName, "Renamed"))
		})
	}
}

func TestRegistryGet_InvalidOverrideFailsUnlessRejected(t *testing.T) {
	home := t.TempDir()
	writeOverride(t, home, "claude", invalidOverride)
	_, err := descriptor.New(home).Get(context.Background(), "claude", nil)
	require.Error(t, err)
	d, err := descriptor.New(home).Get(context.Background(), "claude", func([]byte) bool { return false })
	require.NoError(t, err)
	require.Equal(t, "claude", d.ID)
}

func TestRegistryGet_OverrideWithoutEmbeddedIgnoresAccept(t *testing.T) {
	home := t.TempDir()
	writeOverride(t, home, "custom", renamedClaude(t, "custom"))
	d, err := descriptor.New(home).Get(context.Background(), "custom", func([]byte) bool { return false })
	require.NoError(t, err)
	require.Equal(t, "custom", d.ID)
}

func TestRegistryGet_MalformedOverrideWithoutEmbeddedIsInvalid(t *testing.T) {
	home := t.TempDir()
	writeOverride(t, home, "custom", malformedOverride)
	_, err := descriptor.New(home).Get(context.Background(), "custom", nil)
	require.Error(t, err)
	require.NotErrorIs(t, err, descriptor.ErrUnknown)
}

func TestRegistryList_SortedEmbeddedSet(t *testing.T) {
	list, err := descriptor.New("").List(context.Background(), nil)
	require.NoError(t, err)
	require.Equal(t, []string{"claude", "codex", "hermes"}, idsOf(list))
}

func TestRegistryList_SkipsInvalidOverridesAndIncludesNewOnes(t *testing.T) {
	home := t.TempDir()
	writeOverride(t, home, "claude", invalidOverride)
	writeOverride(t, home, "custom", renamedClaude(t, "custom"))
	writeOverride(t, home, "broken", malformedOverride)
	list, err := descriptor.New(home).List(context.Background(), nil)
	require.NoError(t, err)
	require.Equal(t, []string{"codex", "custom", "hermes"}, idsOf(list))
}

func TestRegistryList_RejectedOverrideFallsBackToEmbedded(t *testing.T) {
	home := t.TempDir()
	writeOverride(t, home, "claude", renamedClaude(t, "claude"))
	list, err := descriptor.New(home).List(context.Background(), func([]byte) bool { return false })
	require.NoError(t, err)
	require.Equal(t, []string{"claude", "codex", "hermes"}, idsOf(list))
	require.NotContains(t, list[0].DisplayName, "Renamed")
}

func TestRegistryList_ReturnsAContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := descriptor.New("").List(ctx, nil)
	require.ErrorIs(t, err, context.Canceled)
}

func TestRegistryGet_ParsesAFileWhenItChangesNotPerLookup(t *testing.T) {
	home := t.TempDir()
	registry := descriptor.New(home)
	get := func(id string) *descriptor.Descriptor {
		found, err := registry.Get(context.Background(), id, nil)
		require.NoError(t, err)
		return found
	}
	writeOverride(t, home, "custom", renamedClaude(t, "custom"))
	embedded, custom := get("claude"), get("custom")

	require.Same(t, embedded, get("claude"))
	require.Same(t, custom, get("custom"))

	writeOverride(t, home, "custom", strings.Replace(renamedClaude(t, "custom"), "Renamed #", "Edited #", 1))

	require.NotSame(t, custom, get("custom"))
}
