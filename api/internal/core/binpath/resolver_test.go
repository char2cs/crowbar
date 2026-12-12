package binpath

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var _ agentport.BinPath = (*Resolver)(nil)

func developerDirWith(
	t *testing.T,
	name string,
	mode os.FileMode,
) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, developerBinDir)
	require.NoError(t, os.MkdirAll(bin, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"), mode))
	return dir
}

func TestResolveProgram(t *testing.T) {
	dev := developerDirWith(t, "tool", 0o755)
	broken := developerDirWith(t, "tool", 0o644)
	tests := []struct {
		name  string
		found string
		goos  string
		dirs  []string
		want  string
	}{
		{"shim on darwin uses developer dir", "/usr/bin/tool", "darwin", []string{dev}, filepath.Join(dev, "usr", "bin", "tool")},
		{"shim skips a dir without an executable", "/usr/bin/tool", "darwin", []string{broken, dev}, filepath.Join(dev, "usr", "bin", "tool")},
		{"shim without developer program stays shim", "/usr/bin/tool", "darwin", []string{"/nonexistent", broken}, "/usr/bin/tool"},
		{"shim of another program is not a shim", "/usr/bin/other", "darwin", []string{dev}, "/usr/bin/other"},
		{"non shim path is left alone", "/opt/homebrew/bin/tool", "darwin", []string{dev}, "/opt/homebrew/bin/tool"},
		{"shim off darwin is left alone", "/usr/bin/tool", "linux", []string{dev}, "/usr/bin/tool"},
		{"bare name stays bare", "tool", "darwin", []string{"/nonexistent"}, "tool"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, resolveProgram("tool", tt.found, tt.goos, tt.dirs))
		})
	}
}

func TestCandidateDeveloperDirs_HonoursTheOverride(t *testing.T) {
	t.Setenv("DEVELOPER_DIR", "/custom/developer/dir")

	assert.Equal(t, "/custom/developer/dir", candidateDeveloperDirs()[0])
}

func TestResolver_ProgramResolvesOnce(t *testing.T) {
	r := NewResolver()

	first := r.Program("go")
	r.found["go"] = "cached"

	assert.True(t, filepath.IsAbs(first), "got %q", first)
	assert.Equal(t, "cached", r.Program("go"))
}

func TestResolver_ResolveSharesTheProgramCache(t *testing.T) {
	r := NewResolver()
	r.found["go"] = "cached"

	assert.Equal(t, "cached", r.Resolve("go"))
	assert.Equal(t, "no-such-program-xyz", r.Resolve("no-such-program-xyz"))
	assert.Equal(t, "no-such-program-xyz", r.found["no-such-program-xyz"])
}

func TestResolver_ProgramUnknownNameStaysBare(t *testing.T) {
	assert.Equal(t, "no-such-program-xyz", NewResolver().Program("no-such-program-xyz"))
}

func TestResolver_Invalidate(t *testing.T) {
	r := NewResolver()
	r.found["go"] = "cached"

	r.Invalidate("go")

	assert.NotEqual(t, "cached", r.Program("go"))
}

func TestResolver_Recover(t *testing.T) {
	live := filepath.Join(t.TempDir(), "live")
	require.NoError(t, os.WriteFile(live, []byte("#!/bin/sh\n"), 0o755))
	tests := []struct {
		name   string
		seed   map[string]string
		want   bool
		wantIn string
	}{
		{"live binary is left alone", map[string]string{"go": live}, false, live},
		{"bare name is left alone", map[string]string{"go": "go"}, false, "go"},
		{"unresolved program is not populated", map[string]string{}, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewResolver()
			r.found = tt.seed

			assert.Equal(t, tt.want, r.Recover("go"))

			assert.Equal(t, tt.wantIn, r.found["go"])
		})
	}
}

func TestResolver_RecoverReResolvesAVanishedBinary(t *testing.T) {
	gone := filepath.Join(t.TempDir(), "usr", "bin", "go")
	r := NewResolver()
	r.found = map[string]string{"go": gone}

	assert.True(t, r.Recover("go"))
	assert.NotEqual(t, gone, r.found["go"])
}

func BenchmarkResolver_Program(
	b *testing.B,
) {
	r := NewResolver()
	r.Program("go")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = r.Program("go")
	}
}
