package modelprobe_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/probecmd"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManifestDoc_AcceptsAnObjectWithOrWithoutAUsableStamp(t *testing.T) {
	rows := `"providers":{"claude":{"models":[{"id":"a","label":"A","status":"current"}]}}`
	cases := map[string]string{
		"an object with a stamp":                       `{"updatedAt":"2026-01-01T00:00:00Z",` + rows + `}`,
		"an object without a stamp is the oldest copy": `{` + rows + `}`,
		"an unparsable stamp is the oldest copy":       `{"updatedAt":"yesterday",` + rows + `}`,
	}
	for name, embedded := range cases {
		t.Run(name, func(t *testing.T) {
			ids, err := parseEmbedded(t, embedded)

			require.NoError(t, err)
			assert.Equal(t, []string{"a"}, ids)
		})
	}
}

func TestManifestDoc_RejectsWhatIsNotAnObject(t *testing.T) {
	for name, embedded := range map[string]string{"an empty body": ``, "a json array": `[]`, "not json": `<html>`} {
		t.Run(name, func(t *testing.T) {
			_, err := parseEmbedded(t, embedded)

			require.ErrorIs(t, err, probecmd.ErrMalformedOutput)
		})
	}
}

func parseEmbedded(
	t *testing.T,
	embedded string,
) (
	ids []string,
	err error,
) {
	t.Helper()
	d, _ := manifestDescriptor(t)
	prober := modelprobe.NewModelProber(newExecutor(t), realPaths(), nil)
	found, err := prober.ProbeManifest(context.Background(), d, []byte(embedded), "", modelprobe.ManifestFetchOff)
	for _, m := range found {
		ids = append(ids, m.ID)
	}
	return ids, err
}

func TestManifestDoc_AnUnstampedRemoteNeverBeatsAStampedBundle(t *testing.T) {
	d, url := manifestDescriptor(t)
	unstamped := []byte(`{"providers":{"claude":{"models":[{"id":"remote","label":"R","status":"current"}]}}}`)
	fetcher := &fakeFetcher{bodies: map[string][]byte{url: unstamped}}

	ids := probeIDs(t, fetcher, d, manifestJSON(1, "bundled"), t.TempDir(), modelprobe.ManifestFetchOn)

	assert.Equal(t, []string{"bundled"}, ids)
}

func newExecutor(t *testing.T) *fakeExecutor {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "provider")
	require.NoError(t, os.WriteFile(exe, []byte("v1"), 0o600))
	return &fakeExecutor{output: catalogueJSON, executable: exe}
}

func realPaths() modelshape.ModelPaths {
	return modelshape.ModelPaths{Select: mapping.Select, Field: mapping.Field}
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
	probecmd.ModelProbeOptions,
	int,
) probecmd.ModelRunner {
	return fakeRunner{exec: e}
}

func (e *fakeExecutor) Call(
	ctx context.Context,
	_ *descriptor.Descriptor,
	_ string,
	_ probecmd.ModelProbeOptions,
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
