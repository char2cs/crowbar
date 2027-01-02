package assemble_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/assemble"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"

	modelproblem "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

const refusingProviderEnv = "CROWBAR_LIFECYCLE_REFUSING_PROVIDER"

func TestMain(m *testing.M) {
	if record := os.Getenv(assemble.RecordingServerEnv); record != "" {
		serveRecording(record)
		return
	}
	if os.Getenv(refusingProviderEnv) != "" {
		serveRefusingProvider()
		return
	}
	os.Exit(m.Run())
}

func serveRefusingProvider() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		if json.Unmarshal(scanner.Bytes(), &req) != nil || len(req.ID) == 0 {
			continue
		}
		reply := map[string]any{"id": req.ID, "result": map[string]string{}}
		if req.Method == "thread/resume" {
			reply = map[string]any{
				"id":    req.ID,
				"error": map[string]any{"code": -32600, "message": "no rollout found for thread id t-dead"},
			}
		}
		line, _ := json.Marshal(reply)
		_, _ = fmt.Fprintln(os.Stdout, string(line))
	}
}

func TestSpawnAssembleRunRefusesAResumeTheProviderLost(t *testing.T) {
	t.Setenv(refusingProviderEnv, "1")
	h := assemble.NewSpawnHarness(t)
	h.ApiTransport = true
	h.Wire(t)
	input := step.Input{Launch: &delivery.SessionLaunch{ResumeID: "t-dead"}}
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", input)
	require.NoError(t, err)
	_, err = h.Assemble.Run(context.Background(), prepared)
	require.ErrorIs(t, err, supplier.ErrSessionRefused)
	require.ErrorIs(t, err, protocol.ErrApidriverSessionLost)
	require.Equal(t, modelproblem.SessionLost, problem.Of(err).Code)
}

func TestSpawnAssembleRun(t *testing.T) {
	h := assemble.NewSpawnHarness(t)
	h.Providers.Mcp = true
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", step.Input{PromptMessage: "hi"})
	require.NoError(t, err)
	assembled, err := h.Assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	require.NotNil(t, assembled.Plan)
	require.Equal(t, "gpt", assembled.Selection.Model)
	require.Empty(t, assembled.AttachArgv)
	require.Contains(t, h.Injection.Recorded, "r1")
	view, ok := h.Live.View("t1")
	require.True(t, ok)
	require.Equal(t, "r1", view.Runner.ID)
}

func TestSpawnAssembleRunTellsOfToolsOnlyWhenTheyReachTheAgent(t *testing.T) {
	tests := []struct {
		name    string
		on      bool
		wire    descriptor.MCPWireSpec
		wantAny bool
	}{
		{name: "tools on", on: true, wire: descriptor.MCPWireSpec{Kind: descriptor.WireKindRelay}, wantAny: true},
		{name: "tools off", wire: descriptor.MCPWireSpec{Kind: descriptor.WireKindRelay}},
		{name: "an agent that takes no tools", on: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := assemble.NewSpawnHarness(t)
			h.Providers.Mcp = tc.on
			prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", step.Input{})
			require.NoError(t, err)
			wired := *prepared.Descriptor
			wired.MCPWire = tc.wire
			prepared.Descriptor = &wired

			assembled, err := h.Assemble.Run(context.Background(), prepared)

			require.NoError(t, err)
			require.Equal(t, tc.wantAny, assembled.Template.Context != "")
			require.Equal(t, tc.wantAny, len(h.Injection.Recorded) > 0)
		})
	}
}

func TestSpawnAssembleRunAbandonsWhenTheToolsCannotBeInjected(t *testing.T) {
	h := assemble.NewSpawnHarness(t)
	h.Inject = (&assemble.FakeInjector{Err: os.ErrPermission}).Inject
	h.Wire(t)
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", step.Input{})
	require.NoError(t, err)

	_, err = h.Assemble.Run(context.Background(), prepared)

	require.ErrorIs(t, err, os.ErrPermission)
	require.NotEmpty(t, h.Dirs.Reaped)
}

func TestSpawnAssembleRunRefusesASecondLiveRunner(t *testing.T) {
	h := assemble.NewSpawnHarness(t)
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", step.Input{})
	require.NoError(t, err)
	_, err = h.Assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	_, err = h.Assemble.Run(context.Background(), prepared)
	require.Error(t, err)
	require.NotEmpty(t, h.Dirs.Reaped)
}

func TestSpawnAssembleRunRefusesAnAgentRemovedWhileItsChatWasStarting(t *testing.T) {
	h := assemble.NewSpawnHarness(t)
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", step.Input{})
	require.NoError(t, err)
	h.Providers.RequireErr = descriptor.ErrUnknown

	_, err = h.Assemble.Run(context.Background(), prepared)

	require.ErrorIs(t, err, descriptor.ErrUnknown)
	require.NotEmpty(t, h.Dirs.Reaped)
	used, err := h.Live.AwaitUnused(context.Background(), "codex")
	require.NoError(t, err)
	require.True(t, used)
}

func TestSpawnAssembleRunWarnsWhenAMovedChatNarrowsItsLevel(t *testing.T) {
	h := assemble.NewSpawnHarness(t)
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", step.Input{MoveNote: "moved"})
	require.NoError(t, err)
	_, err = h.Assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	require.Contains(t, h.Injection.Recorded["r1"], "moved")
}

func serveRecording(
	record string,
) {
	started, err := json.Marshal(map[string]any{"Argv": os.Args, "Env": os.Environ()})
	if err != nil || os.WriteFile(record, started, 0o600) != nil {
		return
	}
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var call struct {
			ID json.RawMessage `json:"id"`
		}
		if json.Unmarshal(scanner.Bytes(), &call) != nil || len(call.ID) == 0 {
			continue
		}
		line, _ := json.Marshal(map[string]any{"id": call.ID, "result": map[string]any{"thread": map[string]string{"id": "s-1"}}})
		_, _ = fmt.Fprintln(os.Stdout, string(line))
	}
}

func TestRegression_EveryBuiltinDescriptorGetsTheCrowbarServersOnEveryChannel(t *testing.T) {
	builtins, err := descriptor.New("").List(context.Background(), func([]byte) bool { return true })
	require.NoError(t, err)
	require.NotEmpty(t, builtins)
	for _, tc := range arrivalCases(builtins) {
		t.Run(tc.name, func(t *testing.T) { requireServersArrive(t, tc) })
	}
}

type arrivalCase struct {
	name    string
	d       *descriptor.Descriptor
	channel assemble.LaunchChannel
	toolsOn bool
	want    []string
}

func arrivalCases(
	builtins []*descriptor.Descriptor,
) (
	cases []arrivalCase,
) {
	for _, d := range builtins {
		cases = append(cases, descriptorArrivals(d)...)
	}
	return cases
}

func descriptorArrivals(
	d *descriptor.Descriptor,
) (
	cases []arrivalCase,
) {
	if !d.MCPWire.Supported() {
		return nil
	}
	for _, channel := range assemble.DeclaredChannels(d) {
		name := d.ID + "/" + channel.Name
		on := arrivalCase{name: name + "/tools on", d: d, channel: channel, toolsOn: true, want: []string{"crw", "crw_git"}}
		off := arrivalCase{name: name + "/tools off", d: d, channel: channel}
		cases = append(cases, on, off)
	}
	return cases
}

func requireServersArrive(
	t *testing.T,
	tc arrivalCase,
) {
	t.Helper()
	h := assemble.NewSpawnHarness(t)
	h.Providers.Mcp = tc.toolsOn
	h.Inject = assemble.NewInjector(h.Providers).Inject
	h.Wire(t)

	got := tc.channel.Receive(t, h, tc.d)

	require.Equal(t, tc.want, got.Servers(t, tc.d.MCPWire))
	assemble.RequireTokenOnlyInEnv(t, got)
}
