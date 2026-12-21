package modelprobe_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/manifest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
)

type recordingExecutor struct {
	modelprobe.ModelExecutor
	cmds []string
}

func (e *recordingExecutor) Executable(
	cmd string,
) string {
	e.cmds = append(e.cmds, cmd)
	return "/missing/" + cmd
}

type recordingFetcher struct {
	urls []string
}

func (f *recordingFetcher) Fetch(
	_ context.Context,
	url string,
) (
	[]byte,
	error,
) {
	f.urls = append(f.urls, url)
	return nil, assert.AnError
}

func selectNothing(
	[]any,
	string,
) []any {
	return nil
}

func TestNewProber_RoutesEachCallToItsRole(t *testing.T) {
	exec := &recordingExecutor{}
	fetcher := &recordingFetcher{}
	prober := modelprobe.NewProber(exec, modelshape.Paths{
		Select: func([]any, string) []any { return nil },
	}, fetcher)
	d, err := descriptor.New("").Get(context.Background(), "claude", nil)
	require.NoError(t, err)
	d.Model.Manifest.URL = "https://example.test/manifest.json"
	embedded := []byte(`{"updatedAt":"2026-01-01T00:00:00Z","providers":{"claude":{"models":[]}}}`)

	_, err = prober.ProbeManifest(context.Background(), d, embedded, "", manifest.FetchOn)
	fingerprint := prober.Fingerprint("claude")

	require.NoError(t, err)
	assert.Equal(t, []string{"https://example.test/manifest.json"}, fetcher.urls)
	assert.Equal(t, "/missing/claude", fingerprint)
	assert.Equal(t, []string{"claude"}, exec.cmds)
}
