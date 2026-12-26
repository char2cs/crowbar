package render

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type FakePromptTexts struct{}

func (FakePromptTexts) HandoffPointer() string {
	return "pointer"
}

func (FakePromptTexts) CapabilitiesInstruction() string {
	return "capabilities"
}

type FakeHookURL struct{}

func (FakeHookURL) Read(
	home string,
) (
	string,
	error,
) {
	return "http://" + home, nil
}

type FakePaths struct{}

func (FakePaths) AttachmentsDir(
	home string,
	threadID string,
) string {
	return filepath.Join(home, "attachments", threadID)
}

func (FakePaths) RelayDir(
	home string,
	threadID string,
) string {
	return filepath.Join(home, "relay", threadID)
}

func (FakePaths) RunnerDir(
	home string,
	threadID string,
	runnerID string,
	provider string,
) string {
	return filepath.Join(home, "runners", threadID, runnerID, provider)
}

type FakeTokens struct{}

func (FakeTokens) MintRunner(
	runnerID string,
) string {
	return "run-" + runnerID
}

func (FakeTokens) MintRelay(
	relayID string,
	_ string,
) string {
	return "relay-" + relayID
}

func ShippedDescriptor(
	t *testing.T,
	id string,
) *spawn.AliasDescriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(context.Background(), id, nil)
	require.NoError(t, err)
	return d
}

type FakeInjector struct {
	Injection mcpinject.Injection
	Err       error
	Requests  []mcpinject.Request
}

func (i *FakeInjector) Inject(
	_ context.Context,
	req mcpinject.Request,
) (
	mcpinject.Injection,
	error,
) {
	i.Requests = append(i.Requests, req)
	return i.Injection, i.Err
}

type FakeBinPath struct{}

func (FakeBinPath) Resolve(
	name string,
) string {
	path, err := exec.LookPath(name)
	if err != nil {
		return name
	}
	return path
}
