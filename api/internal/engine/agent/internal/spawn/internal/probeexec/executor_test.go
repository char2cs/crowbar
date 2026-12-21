package probeexec_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/probeexec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runproc"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
	"github.com/char2cs/crowbar/api/internal/testutil/process"
)

type binPathStub map[string]string

func (b binPathStub) Resolve(name string) string {
	return b[name]
}

var (
	_ discovery.ModelExecutor = (*probeexec.Executor)(nil)
	_ discovery.SlashExecutor = (*probeexec.Executor)(nil)
)

func helperDescriptor(clear ...string) (d *descriptor.Descriptor) {
	d = &descriptor.Descriptor{ID: "p"}
	d.Spawn.Cmd = os.Args[0]
	d.Spawn.Env.Clear = clear
	return d
}

func protocolCall(
	ctx context.Context,
	d *descriptor.Descriptor,
	endpoint probeexec.Endpoint,
	method string,
	params map[string]any,
) (
	[]byte,
	error,
) {
	return protocol.CallOnce(ctx, d, protocol.Endpoint{
		Argv: endpoint.Argv,
		Env:  endpoint.Env,
		Run:  protocol.ConnectExec(endpoint.Run),
	}, method, params)
}

func TestProbeExecutor_Executable(t *testing.T) {
	executor := probeexec.NewExecutor(binPathStub{"claude": "/opt/bin/claude"}, nil, nil)

	assert.Equal(t, "/opt/bin/claude", executor.Executable("claude"))
}

func TestProbeExecutor_Command(t *testing.T) {
	dir := t.TempDir()
	resolved, err := filepath.EvalSymlinks(dir)
	require.NoError(t, err)
	tests := []struct {
		name string
		mode string
		d    *descriptor.Descriptor
		want string
	}{
		{name: "runs in the working directory", mode: "pwd", d: helperDescriptor(), want: resolved},
		{name: "clears the declared variables", mode: "env", d: helperDescriptor(process.HelperPayload), want: ""},
		{name: "keeps the others", mode: "env", d: helperDescriptor(), want: "kept"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			opts := spawn.ProbeOptions{Env: append(process.HelperEnv(tc.mode, "kept"), "PWD=/stale")}

			out, err := probeexec.NewExecutor(nil, nil, nil).Command(tc.d, dir, opts, budgetLimit).Run(context.Background(), nil)

			require.NoError(t, err)
			assert.Equal(t, tc.want, string(out))
		})
	}
}

func TestProbeExecutor_Command_LimitsStdout(t *testing.T) {
	opts := spawn.ProbeOptions{Env: process.HelperEnv("stdout", "0123456789")}

	_, err := probeexec.NewExecutor(nil, nil, nil).Command(helperDescriptor(), t.TempDir(), opts, 4).Run(context.Background(), nil)

	require.ErrorIs(t, err, runproc.ErrOutputLimit)
}

func TestProbeExecutor_Call(t *testing.T) {
	ws := peer.NewFakeWS(t)
	d := &descriptor.Descriptor{ID: "p"}
	d.Runtime.API.Delivery = descriptor.APIDeliveryWebsocket
	d.Runtime.API.StaticURL = ws.URL(ws.NewTicket())
	d.Runtime.API.Handshake.Call = "hello"
	go answerCalls(ws)

	raw, err := probeexec.NewExecutor(nil, nil, protocolCall).Call(t.Context(), d, t.TempDir(), spawn.ProbeOptions{}, "list", map[string]any{})

	require.NoError(t, err)
	assert.JSONEq(t, `{"n":2}`, string(raw))
}

func TestProbeExecutor_Call_RefusesANonWebsocketDelivery(t *testing.T) {
	d := &descriptor.Descriptor{ID: "p"}

	_, err := probeexec.NewExecutor(nil, nil, protocolCall).Call(t.Context(), d, t.TempDir(), spawn.ProbeOptions{}, "list", nil)

	require.ErrorContains(t, err, "cannot make a one-off call")
}

func TestProbeExecutor_Call_HandsTheConnectCommandAProbeEnvironment(t *testing.T) {
	d := helperDescriptor(process.HelperPayload)
	d.Runtime.API.Connect = []string{os.Args[0]}
	var got probeexec.Endpoint
	call := func(
		ctx context.Context,
		_ *descriptor.Descriptor,
		endpoint probeexec.Endpoint,
		_ string,
		_ map[string]any,
	) (
		[]byte,
		error,
	) {
		got = endpoint
		return endpoint.Run(ctx, endpoint.Argv, process.HelperEnv("stdout", "connected"))
	}
	opts := spawn.ProbeOptions{Env: []string{"KEPT=1", process.HelperPayload + "=x"}}

	raw, err := probeexec.NewExecutor(nil, nil, call).Call(t.Context(), d, t.TempDir(), opts, "list", nil)

	require.NoError(t, err)
	assert.Equal(t, "connected", string(raw))
	assert.Equal(t, d.Runtime.API.Connect, got.Argv)
	assert.Contains(t, got.Env, "KEPT=1")
	assert.NotContains(t, got.Env, process.HelperPayload+"=x")
}

func answerCalls(ws *peer.FakeWS) {
	for frame := range ws.Frames {
		var req struct {
			ID json.RawMessage `json:"id"`
		}
		if json.Unmarshal(frame, &req) != nil || len(req.ID) == 0 {
			continue
		}
		if ws.Send([]byte(`{"id":`+string(req.ID)+`,"result":{"n":2}}`)) != nil {
			return
		}
	}
}

const budgetLimit = 1 << 20

func TestMain(m *testing.M) {
	os.Exit(process.HelperMain(m))
}
