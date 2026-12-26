package probe_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/probe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const claude = "claude"

type fakePaths struct{}

func (fakePaths) AttachmentsDir(
	home string,
	threadID string,
) string {
	return filepath.Join(home, "attachments", threadID)
}

func (fakePaths) RelayDir(
	home string,
	threadID string,
) string {
	return filepath.Join(home, "relay", threadID)
}

func (fakePaths) RunnerDir(
	home string,
	threadID string,
	runnerID string,
	providerID string,
) string {
	return filepath.Join(home, "runners", threadID, runnerID, providerID)
}

type fakeBin struct{}

func (fakeBin) Resolve(
	string,
) string {
	return os.Args[0]
}

type fakeHookURL struct{}

func (fakeHookURL) Read(
	home string,
) (
	string,
	error,
) {
	return "http://127.0.0.1:7777/" + filepath.Base(home), nil
}

type fakeServers struct{}

func (fakeServers) Names(
	context.Context,
	string,
	string,
) (
	[]string,
	error,
) {
	return []string{"extra"}, nil
}

type noPreferences struct{}

func (noPreferences) FindByKey(
	context.Context,
	string,
) (
	*domainagent.ProviderPreference,
	error,
) {
	return nil, nil
}

func (noPreferences) Save(
	context.Context,
	domainagent.ProviderPreference,
) error {
	return nil
}

func (noPreferences) Delete(
	context.Context,
	string,
) error {
	return nil
}

func newStages(
	t *testing.T,
) (
	stages probe.SpawnStages,
	home string,
) {
	t.Helper()
	home = t.TempDir()
	stages = probe.NewSpawnStages(
		fakeBin{}, fakeServers{}, fakeHookURL{}, home, fakePaths{},
		lookup.NewDescriptors(descriptor.New(home)), provider.NewToolSwitch(noPreferences{}),
	)
	return stages, home
}

func TestSpawnStages_AttachmentsLiveUnderThePathsPortDirectory(t *testing.T) {
	stages, home := newStages(t)

	stored, err := stages.Attachments.Upload("t1", "u1", "note.txt", []byte("hello"))

	require.NoError(t, err)
	data, _, err := stages.Attachments.Get("t1", stored.FileName)
	require.NoError(t, err)
	assert.Equal(t, "hello", string(data))
	assert.DirExists(t, filepath.Join(home, "attachments", "t1"))
}

func TestSpawnStages_ProbeExecutorResolvesThroughTheBinPathPort(t *testing.T) {
	stages, _ := newStages(t)

	assert.Equal(t, os.Args[0], stages.Probes.Executable("claude"))
}

func TestSpawnStages_LauncherRefusesAnEmptyCommand(t *testing.T) {
	stages, _ := newStages(t)

	_, err := stages.Launcher.Launch(t.Context(), nil, nil, "")

	require.ErrorIs(t, err, spawn.ErrEmptyCommand)
}
