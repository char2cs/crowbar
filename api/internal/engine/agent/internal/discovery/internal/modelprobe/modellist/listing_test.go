package modellist_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/probe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func codexFixture(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "codex_debug_models.json"))
	require.NoError(t, err)
	return string(raw)
}

func probeModels(
	t *testing.T,
	d *descriptor.Descriptor,
	output string,
) (
	[]modelshape.Shape,
	error,
) {
	t.Helper()
	exec := &fakeExecutor{output: output}
	prober := modelprobe.NewProber(exec, realPaths(), nil)
	return prober.Probe(context.Background(), d, spawn.ProbeOptions{Cwd: t.TempDir()})
}

func byID(found []modelshape.Shape) (
	out map[string]modelshape.Shape,
) {
	out = map[string]modelshape.Shape{}
	for _, m := range found {
		out[m.ID] = m
	}
	return out
}

func TestProber_Probe_Errors(t *testing.T) {
	codex := loadDescriptor(t, "codex")
	cases := []struct {
		name   string
		d      *descriptor.Descriptor
		output string
		cwd    string
		want   error
	}{
		{"no descriptor", nil, "{}", "/", probe.ErrUnsupported},
		{"no discover block", loadDescriptor(t, "claude"), "{}", "/", probe.ErrUnsupported},
		{"malformed output", codex, "not json", "/", probe.ErrMalformedOutput},
		{"relative worktree", codex, "{}", "relative", probe.ErrInvalidWorkdir},
		{"missing worktree", codex, "{}", "/nonexistent-worktree", probe.ErrInvalidWorkdir},
		{"empty worktree", codex, "{}", "", probe.ErrInvalidWorkdir},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prober := modelprobe.NewProber(&fakeExecutor{output: tc.output}, realPaths(), nil)

			_, err := prober.Probe(context.Background(), tc.d, spawn.ProbeOptions{Cwd: tc.cwd})

			assert.ErrorIs(t, err, tc.want)
		})
	}
}

func TestProber_Probe_ACommandFailureIsReported(t *testing.T) {
	exec := &fakeExecutor{err: errors.New("boom")}
	prober := modelprobe.NewProber(exec, realPaths(), nil)

	_, err := prober.Probe(context.Background(), loadDescriptor(t, "codex"), spawn.ProbeOptions{Cwd: t.TempDir()})

	assert.EqualError(t, err, "boom")
}

func TestProber_Probe_APIFailureAndOversizeAreReported(t *testing.T) {
	hermes := loadDescriptor(t, "hermes")
	hermes.Model.Discover.MaxStdoutBytes = 4
	cases := []struct {
		name string
		exec *fakeExecutor
		want error
	}{
		{"call failure", &fakeExecutor{err: errors.New("offline")}, errors.New("offline")},
		{"oversize reply", &fakeExecutor{output: `{"providers":[]}`}, probe.ErrMalformedOutput},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prober := modelprobe.NewProber(tc.exec, realPaths(), nil)

			_, err := prober.Probe(context.Background(), hermes, spawn.ProbeOptions{Cwd: t.TempDir()})

			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want.Error())
		})
	}
}

func loadDescriptor(
	t *testing.T,
	id string,
) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New("").Get(context.Background(), id, nil)
	require.NoError(t, err)
	return d
}

func newExecutor(t *testing.T) *fakeExecutor {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "provider")
	require.NoError(t, os.WriteFile(exe, []byte("v1"), 0o600))
	return &fakeExecutor{output: catalogueJSON, executable: exe}
}

func realPaths() modelshape.Paths {
	return modelshape.Paths{Select: mapping.Select, Field: mapping.Field}
}

type fakeExecutor struct {
	mu         sync.Mutex
	output     string
	err        error
	executable string
	calls      []string
	started    chan struct{}
	release    chan struct{}
}

func (e *fakeExecutor) Executable(string) string {
	return e.executable
}

func (e *fakeExecutor) Command(
	*descriptor.Descriptor,
	string,
	spawn.ProbeOptions,
	int,
) port.ProbeRunner {
	return fakeRunner{exec: e}
}

func (e *fakeExecutor) Call(
	ctx context.Context,
	_ *descriptor.Descriptor,
	_ string,
	_ spawn.ProbeOptions,
	method string,
	_ map[string]any,
) (
	[]byte,
	error,
) {
	return e.reply(ctx, method)
}

func (e *fakeExecutor) reply(
	ctx context.Context,
	call string,
) (
	[]byte,
	error,
) {
	e.mu.Lock()
	e.calls = append(e.calls, call)
	e.mu.Unlock()
	if e.started != nil {
		close(e.started)
		select {
		case <-e.release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return []byte(e.output), e.err
}

func (e *fakeExecutor) set(
	output string,
	err error,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.output = output
	e.err = err
}

const catalogueJSON = `{"models":[` +
	`{"slug":"m1","display_name":"M1","visibility":"list","priority":1,` +
	`"default_reasoning_level":"low","supported_reasoning_levels":[{"effort":"low"},{"effort":"high"}]},` +
	`{"slug":"m2","display_name":"M2","visibility":"list","priority":2}]}`

type fakeRunner struct {
	exec *fakeExecutor
}

func (r fakeRunner) Run(
	ctx context.Context,
	argv []string,
) (
	[]byte,
	error,
) {
	return r.exec.reply(ctx, strings.Join(argv, " "))
}
