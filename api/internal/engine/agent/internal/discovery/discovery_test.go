package discovery_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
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

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (
	int,
	error,
) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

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
	ctx context.Context,
	argv []string,
) (
	[]byte,
	error,
) {
	return r.exec.reply(ctx, strings.Join(argv, " "))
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

func TestDiscovery_RefreshDoesNotBlockTheCaller(t *testing.T) {
	exec := newExecutor(t)
	exec.started = make(chan struct{})
	exec.release = make(chan struct{})
	d := newDiscovery(exec, nil, newMemoryStore())

	d.Refresh(context.Background(), loadDescriptor(t, "codex"), t.TempDir())
	<-exec.started
	assert.Empty(t, d.Models("codex"))
	close(exec.release)

	awaitModels(t, d, "codex", []string{"m1", "m2"})
	d.Close()
}

func TestDiscovery_StoresTheProbeResult(t *testing.T) {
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

func TestDiscovery_AFailedProbeLogsOnceNamingTheProvider(t *testing.T) {
	buf := &syncBuffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	exec := newExecutor(t)
	exec.set("", errors.New("deadline exceeded"))
	d := newDiscovery(exec, nil, newMemoryStore())
	codex := loadDescriptor(t, "codex")

	d.Refresh(context.Background(), codex, t.TempDir())
	require.Eventually(t, func() bool { return buf.String() != "" }, awaitFor, awaitTick)
	d.Close()

	assert.Equal(t, 1, strings.Count(buf.String(), "level=WARN"))
	assert.Contains(t, buf.String(), "provider=codex")
	assert.Contains(t, buf.String(), "deadline exceeded")
}

func TestDiscovery_AFailedProbeAfterADiskSeedKeepsTheCatalogue(t *testing.T) {
	home := t.TempDir()
	first := newDiscovery(newExecutor(t), nil, newMemoryStore())
	first.Refresh(context.Background(), loadDescriptor(t, "codex"), home)
	awaitModels(t, first, "codex", []string{"m1", "m2"})
	cached := filepath.Join(home, "model-discover-cache", "codex.json")
	require.Eventually(t, func() bool { _, err := os.Stat(cached); return err == nil }, awaitFor, awaitTick)
	first.Close()
	failing := newExecutor(t)
	failing.set("", errors.New("offline"))
	second := newDiscovery(failing, nil, newMemoryStore())

	second.Refresh(context.Background(), loadDescriptor(t, "codex"), home)
	second.Close()

	assert.Equal(t, []string{"m1", "m2"}, second.Models("codex"))
}

func TestDiscovery_ACancelledLifecycleStoresNothing(t *testing.T) {
	home := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	d := newDiscovery(newExecutor(t), nil, newMemoryStore())
	cancel()

	d.Refresh(ctx, loadDescriptor(t, "codex"), home)
	d.Close()

	assert.Empty(t, d.Models("codex"))
	_, err := os.Stat(filepath.Join(home, "model-discover-cache", "codex.json"))
	assert.True(t, os.IsNotExist(err))
}

func TestDiscovery_RefreshIgnoresDescriptorsWithoutADiscoverBlock(t *testing.T) {
	d := newDiscovery(newExecutor(t), nil, newMemoryStore())

	d.Refresh(context.Background(), nil, t.TempDir())
	d.Refresh(context.Background(), &descriptor.Descriptor{ID: "bare"}, t.TempDir())
	d.RefreshManifest(context.Background(), nil, t.TempDir(), nil)
	d.RefreshManifest(context.Background(), loadDescriptor(t, "codex"), t.TempDir(), nil)
	d.Close()

	assert.Empty(t, d.Models("bare"))
}

func TestDiscovery_CloseIsIdempotentAndStopsNewRefreshes(t *testing.T) {
	exec := newExecutor(t)
	d := newDiscovery(exec, nil, newMemoryStore())

	d.Close()
	d.Close()
	d.Refresh(context.Background(), loadDescriptor(t, "codex"), t.TempDir())

	assert.Empty(t, d.Models("codex"))
	assert.Empty(t, exec.calls)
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

func TestDiscovery_ModelsEffortsAndDefaultsComeFromTheStoredCatalogue(t *testing.T) {
	exec := newExecutor(t)
	exec.set(`{"cur":"b","models":[{"slug":"a","display_name":"A","visibility":"list","priority":1,`+
		`"supported_reasoning_levels":[{"effort":"low"},{"effort":"high"}],"default_reasoning_level":"high"},`+
		`{"slug":"b","display_name":"B","visibility":"list","priority":2,`+
		`"supported_reasoning_levels":[{"effort":"high"},{"effort":"max"}]}]}`, nil)
	codex := loadDescriptor(t, "codex")
	codex.Model.Discover.CurrentID = "{cur}"
	d := newDiscovery(exec, nil, newMemoryStore())

	d.Refresh(context.Background(), codex, t.TempDir())
	awaitModels(t, d, "codex", []string{"a", "b"})
	d.Close()

	assert.Equal(t, []string{"low", "high", "max"}, d.Efforts("codex", ""))
	assert.Equal(t, []string{"high", "max"}, d.Efforts("codex", "b"))
	assert.Equal(t, "high", d.DefaultEffort("codex", "a"))
	assert.Equal(t, "b", d.DefaultModel("codex"))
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

func TestInventory_AProviderThatDiscoversAnswersFromTheLiveCatalogue(t *testing.T) {
	live := newDiscovery(newExecutor(t), nil, newMemoryStore())
	codex := loadDescriptor(t, "codex")
	live.Refresh(context.Background(), codex, t.TempDir())
	awaitModels(t, live, "codex", []string{"m1", "m2"})
	live.Close()
	inventory := discovery.NewInventory(live, "", nil)

	assert.Equal(t, []string{"m1", "m2"}, inventory.Models(codex))
	assert.Equal(t, []string{"low", "high"}, inventory.Efforts(codex, "m1"))
	assert.Equal(t, "low", inventory.DefaultEffort(codex, "m1"))
	assert.Empty(t, inventory.DefaultModel(codex))
}

func TestInventory_AProviderThatDoesNotDiscoverAnswersFromItsDescriptor(t *testing.T) {
	claude := &descriptor.Descriptor{ID: "static", Model: &descriptor.ModelSpec{Available: []string{"sonnet", "opus"}}}
	live := newDiscovery(newExecutor(t), nil, newMemoryStore())
	inventory := discovery.NewInventory(live, "", nil)

	assert.Equal(t, []string{"sonnet", "opus"}, inventory.Models(claude))
	assert.Equal(t, discovery.Efforts(claude, "sonnet"), inventory.Efforts(claude, "sonnet"))
	assert.Empty(t, inventory.DefaultModel(claude))
	assert.Empty(t, inventory.DefaultEffort(claude, "sonnet"))
}

func TestInventory_WithoutALiveCatalogueEveryProviderAnswersFromItsDescriptor(t *testing.T) {
	codex := loadDescriptor(t, "codex")
	inventory := discovery.NewInventory(discovery.Discovery{}, "", nil)

	assert.Equal(t, discovery.Models(codex), inventory.Models(codex))
	assert.Empty(t, inventory.DefaultModel(codex))
}
