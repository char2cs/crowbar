package discovery_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/process"
)

func loadCodex(t *testing.T) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(t.Context(), "codex", nil)
	require.NoError(t, err)
	return d
}

func TestSelectionFunctionsAgreeWithEachOther(t *testing.T) {
	d := loadCodex(t)
	tests := []struct {
		name string
		sel  discovery.Selection
	}{
		{"empty selection", discovery.Selection{}},
		{"model selected", discovery.Selection{Model: "gpt-5"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertSelectionAgrees(t, d, tc.sel)
		})
	}
	assert.NotPanics(t, func() { discovery.Models(d) })
	assert.NotPanics(t, func() { discovery.Efforts(d, "gpt-5") })
}

func assertSelectionAgrees(
	t *testing.T,
	d *descriptor.Descriptor,
	sel discovery.Selection,
) {
	t.Helper()
	assert.False(t, discovery.RestartRequired(d, sel, sel))
	first := discovery.Steps(d, sel)
	second := discovery.Steps(d, sel)
	assert.Equal(t, first, second)
	assert.NotPanics(t, func() { discovery.APISteps(d, sel) })
}

func TestConstructorsBuild(t *testing.T) {
	tests := []struct {
		name string
		got  any
	}{
		{"manifest fetch", discovery.NewManifestFetch(nil)},
		{"manifest http fetcher", discovery.NewManifestHTTPFetcher(http.DefaultClient)},
		{"model prober", discovery.NewModelProber(nil, discovery.ModelPaths{}, nil)},
		{"slash prober", discovery.NewSlashProber(nil, discovery.ModelPaths{})},
		{"inventory", discovery.NewInventory(discovery.Discovery{}, "", nil)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.NotNil(t, tc.got)
		})
	}
}

const catalogueJSON = `{"models":[` +
	`{"slug":"m1","display_name":"M1","visibility":"list","priority":1,` +
	`"default_reasoning_level":"low","supported_reasoning_levels":[{"effort":"low"},{"effort":"high"}]},` +
	`{"slug":"m2","display_name":"M2","visibility":"list","priority":2}]}`

const (
	awaitFor  = 5 * time.Second
	awaitTick = time.Millisecond
)

func awaitModels(
	t *testing.T,
	d discovery.Discovery,
	id string,
	want []string,
) {
	t.Helper()
	require.Eventually(t, func() bool { return slices.Equal(d.Models(id), want) }, awaitFor, awaitTick)
}

func realPaths() modelshape.Paths {
	return modelshape.Paths{Select: mapping.Select, Field: mapping.Field}
}

type fakeRunner struct {
	exec *fakeExecutor
}

func (r fakeRunner) Run(
	context.Context,
	[]string,
) (
	[]byte,
	error,
) {
	return []byte(r.exec.output), nil
}

type fakeExecutor struct {
	output     string
	executable string
}

func (e *fakeExecutor) Executable(string) string {
	return e.executable
}

func (e *fakeExecutor) Command(
	*descriptor.Descriptor,
	string,
	spawn.ProbeOptions,
	int,
) process.Probe {
	return fakeRunner{exec: e}
}

func (e *fakeExecutor) Call(
	context.Context,
	*descriptor.Descriptor,
	string,
	spawn.ProbeOptions,
	string,
	map[string]any,
) (
	[]byte,
	error,
) {
	return []byte(e.output), nil
}

type memoryStore struct {
	mu   sync.Mutex
	rows map[string]selection.ManifestSetting
	err  error
}

func newMemoryStore() *memoryStore {
	return &memoryStore{rows: map[string]selection.ManifestSetting{}}
}

func (s *memoryStore) FindByKey(
	_ context.Context,
	id string,
) (
	*selection.ManifestSetting,
	error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return nil, s.err
	}
	row, ok := s.rows[id]
	if !ok {
		return nil, nil
	}
	return &row, nil
}

func (s *memoryStore) Save(
	_ context.Context,
	item selection.ManifestSetting,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return s.err
	}
	s.rows[item.ID] = item
	return nil
}

func (s *memoryStore) Delete(
	_ context.Context,
	id string,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.rows, id)
	return nil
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

func newDiscovery(
	exec *fakeExecutor,
	fetcher discovery.ManifestFetcher,
	store *memoryStore,
) discovery.Discovery {
	prober := discovery.NewModelProber(exec, realPaths(), fetcher)
	return discovery.New(prober, discovery.NewManifestFetch(store))
}

func newExecutor(t *testing.T) *fakeExecutor {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "provider")
	require.NoError(t, os.WriteFile(exe, []byte("v1"), 0o600))
	return &fakeExecutor{output: catalogueJSON, executable: exe}
}

func TestDiscovery_RefreshStoresWhatTheProviderReports(t *testing.T) {
	d := newDiscovery(newExecutor(t), nil, newMemoryStore())

	d.Refresh(context.Background(), loadDescriptor(t, "codex"), t.TempDir())
	awaitModels(t, d, "codex", []string{"m1", "m2"})
	d.Close()

	assert.Equal(t, []string{"low", "high"}, d.Efforts("codex", "m1"))
	assert.Equal(t, []string{"low", "high"}, d.Efforts("codex", ""))
	assert.Equal(t, "low", d.DefaultEffort("codex", "m1"))
	assert.Empty(t, d.DefaultModel("codex"))
	assert.Empty(t, d.Models("unknown"))
}

func refreshManifest(
	t *testing.T,
	store *memoryStore,
) (
	dis discovery.Discovery,
	fetcher *fakeFetcher,
	id string,
) {
	t.Helper()
	d, url := manifestDescriptor(t)
	fetcher = &fakeFetcher{bodies: map[string][]byte{url: manifestJSON(2, "remote")}}
	dis = newDiscovery(newExecutor(t), fetcher, store)
	dis.RefreshManifest(context.Background(), d, t.TempDir(), manifestJSON(1, "bundled"))
	return dis, fetcher, d.ID
}

func TestDiscovery_RefreshManifestSeedsTheEmbeddedCopyThenTakesTheNewerRemote(t *testing.T) {
	dis, fetcher, id := refreshManifest(t, newMemoryStore())

	awaitModels(t, dis, id, []string{"remote"})
	dis.Close()

	assert.Equal(t, 1, fetcher.count())
}

func TestDiscovery_RefreshManifestWithTheSwitchOffNeverFetches(t *testing.T) {
	store := newMemoryStore()
	require.NoError(t, discovery.NewManifestFetch(store).Disable(context.Background()))
	dis, fetcher, id := refreshManifest(t, store)

	assert.Equal(t, []string{"bundled"}, dis.Models(id))
	dis.Close()

	assert.Zero(t, fetcher.count())
	assert.Equal(t, []string{"bundled"}, dis.Models(id))
}

type fakeFetcher struct {
	mu     sync.Mutex
	bodies map[string][]byte
	urls   []string
}

func (f *fakeFetcher) Fetch(
	_ context.Context,
	url string,
) (
	[]byte,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.urls = append(f.urls, url)
	body, ok := f.bodies[url]
	if !ok {
		return nil, fmt.Errorf("manifest fetch: status %d", 404)
	}
	return body, nil
}

func (f *fakeFetcher) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.urls)
}

func manifestDescriptor(t *testing.T) (
	*descriptor.Descriptor,
	string,
) {
	t.Helper()
	d := loadDescriptor(t, "claude")
	d.Model.Manifest.URL = "https://example.test/old/model-manifest.json"
	return d, d.Model.Manifest.URL
}

func manifestJSON(
	hours int,
	ids ...string,
) []byte {
	epoch, _ := time.Parse(time.RFC3339, manifestEpoch)
	rows := ""
	for i, id := range ids {
		if i > 0 {
			rows += ","
		}
		rows += fmt.Sprintf(`{"id":%q,"label":%q,"status":"current","efforts":["low"]}`, id, id)
	}
	stamp := epoch.Add(time.Duration(hours) * time.Hour).Format(time.RFC3339)
	return []byte(fmt.Sprintf(`{"updatedAt":%q,"providers":{"claude":{"models":[%s]}}}`, stamp, rows))
}

const manifestEpoch = "2026-01-01T00:00:00Z"
