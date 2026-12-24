package file_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

const (
	signalDeadline = 10 * time.Second
	touchInterval  = 500 * time.Millisecond
)

type signalSink struct {
	signals chan event.Signal
}

func (s *signalSink) Signal(
	sig event.Signal,
) {
	s.signals <- sig
}

func newEngine(
	t *testing.T,
) (
	engine *file.Engine,
	sink *signalSink,
) {
	t.Helper()
	sink = &signalSink{signals: make(chan event.Signal, 64)}
	engine = file.New(sink)
	t.Cleanup(engine.Close)
	return engine, sink
}

func writeFile(
	t *testing.T,
	dir string,
	name string,
	content string,
) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
}

func awaitTarget(
	t *testing.T,
	sink *signalSink,
	target string,
	touch func(),
) event.Signal {
	t.Helper()
	deadline := time.After(signalDeadline)
	tick := time.NewTicker(touchInterval)
	defer tick.Stop()
	for {
		sig := nextSignal(t, sink, tick.C, deadline, touch)
		if sig.Target == target {
			return sig
		}
	}
}

func nextSignal(
	t *testing.T,
	sink *signalSink,
	tick <-chan time.Time,
	deadline <-chan time.Time,
	touch func(),
) event.Signal {
	t.Helper()
	for {
		select {
		case sig := <-sink.signals:
			return sig
		case <-tick:
			touch()
		case <-deadline:
			require.FailNow(t, "no signal before the deadline")
		}
	}
}

type treeCase struct {
	name  string
	files []string
	dir   string
	want  []string
	fails bool
}

func runTreeCase(
	t *testing.T,
	tt treeCase,
) {
	t.Helper()
	root := t.TempDir()
	for _, name := range tt.files {
		writeFile(t, root, name, "x")
	}
	engine, _ := newEngine(t)

	nodes, err := engine.Tree(root, tt.dir)

	if tt.fails {
		require.Error(t, err)
		return
	}
	require.NoError(t, err)
	names := make([]string, 0, len(nodes))
	for _, node := range nodes {
		names = append(names, node.Name)
	}
	assert.Equal(t, tt.want, names)
}

func TestEngine_Tree(t *testing.T) {
	tests := []treeCase{
		{name: "lists files", files: []string{"main.go", "README.md"}, want: []string{"README.md", "main.go"}},
		{name: "skips the default exclude list", files: []string{".git", ".DS_Store", "a.txt"}, want: []string{"a.txt"}},
		{name: "missing directory fails", dir: "nope", fails: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runTreeCase(t, tt)
		})
	}
}

func TestEngine_Content(t *testing.T) {
	root := t.TempDir()
	engine, _ := newEngine(t)
	hostPath := filepath.Join(root, "h.txt")

	_, writeErr := engine.WriteContent(t.Context(), root, "a/b.txt", file.Replacement{Content: "hello"})
	_, hostWriteErr := engine.WriteHostContent(t.Context(), hostPath, file.Replacement{Content: "host"})
	require.NoError(t, writeErr)
	require.NoError(t, hostWriteErr)
	inRoot, rootErr := engine.ReadContent(root, "a/b.txt")
	onHost, hostErr := engine.ReadHostContent(hostPath)

	require.NoError(t, rootErr)
	require.NoError(t, hostErr)
	assert.Equal(t, "hello", inRoot.Content)
	assert.Equal(t, "host", onHost.Content)
}

func TestEngine_OneOfTwoSavesOfOneVersionWins(t *testing.T) {
	engine, _ := newEngine(t)
	root := t.TempDir()
	writeFile(t, root, "a.txt", "read")
	require.NoError(t, os.Symlink("a.txt", filepath.Join(root, "link")))
	read, err := engine.ReadContent(root, "a.txt")
	require.NoError(t, err)
	paths := []string{"a.txt", "link", "a.txt", "link"}
	start := make(chan struct{})
	results := make(chan error, len(paths))
	for _, path := range paths {
		go func() {
			<-start
			_, err := engine.WriteContent(t.Context(), root, path, file.Replacement{Content: path, BaseVersion: read.Version})
			results <- err
		}()
	}

	close(start)

	won := 0
	for range paths {
		if err := <-results; err != nil {
			require.ErrorIs(t, err, file.ErrDocumentChanged)
			continue
		}
		won++
	}
	assert.Equal(t, 1, won)
}

func TestEngine_ContentRejectsPathEscape(t *testing.T) {
	engine, _ := newEngine(t)
	root := t.TempDir()

	_, readErr := engine.ReadContent(root, "../outside")
	_, writeErr := engine.WriteContent(t.Context(), root, "../outside", file.Replacement{Content: "x"})

	require.Error(t, readErr)
	require.Error(t, writeErr)
}

type mutateCase struct {
	name   string
	op     string
	seed   []string
	exists []string
	absent []string
	fails  bool
}

func applyMutation(
	engine *file.Engine,
	root string,
	op string,
) error {
	switch op {
	case "create-file":
		return engine.CreateFile(root, "new.txt")
	case "create-dir":
		return engine.CreateDir(root, "d")
	case "copy":
		return engine.Copy(root, "a.txt", "b.txt")
	case "rename":
		return engine.Rename(root, "a.txt", "b.txt")
	default:
		return engine.Delete(root, "a.txt")
	}
}

func runMutateCase(
	t *testing.T,
	tt mutateCase,
) {
	t.Helper()
	root := t.TempDir()
	for _, name := range tt.seed {
		writeFile(t, root, name, "x")
	}
	engine, _ := newEngine(t)

	err := applyMutation(engine, root, tt.op)

	if tt.fails {
		require.Error(t, err)
		return
	}
	require.NoError(t, err)
	for _, name := range tt.exists {
		_, statErr := os.Stat(filepath.Join(root, name))
		require.NoError(t, statErr)
	}
	for _, name := range tt.absent {
		_, statErr := os.Stat(filepath.Join(root, name))
		require.ErrorIs(t, statErr, os.ErrNotExist)
	}
}

func TestEngine_Mutate(t *testing.T) {
	tests := []mutateCase{
		{name: "create file", op: "create-file", exists: []string{"new.txt"}},
		{name: "create file refuses an existing file", op: "create-file", seed: []string{"new.txt"}, fails: true},
		{name: "create directory", op: "create-dir", exists: []string{"d"}},
		{name: "copy", op: "copy", seed: []string{"a.txt"}, exists: []string{"a.txt", "b.txt"}},
		{name: "rename", op: "rename", seed: []string{"a.txt"}, exists: []string{"b.txt"}, absent: []string{"a.txt"}},
		{name: "delete", op: "delete", seed: []string{"a.txt"}, absent: []string{"a.txt"}},
		{name: "rename without a source fails", op: "rename", fails: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runMutateCase(t, tt)
		})
	}
}

func runWatchCase(
	t *testing.T,
	key string,
) {
	t.Helper()
	root := t.TempDir()
	engine, sink := newEngine(t)
	require.NoError(t, engine.Watch(root, key, nil, nil))

	got := awaitTarget(t, sink, key, func() { writeFile(t, root, "a.txt", "x") })

	assert.Equal(t, event.FsChanged, got.Name)
}

func TestEngine_WatchSignalsTheKey(t *testing.T) {
	tests := []struct {
		name string
		key  string
	}{
		{name: "owner key", key: "folder-1"},
		{name: "viewer key", key: "thread-7"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runWatchCase(t, tt.key)
		})
	}
}

func TestEngine_WatchFileSignalsThePath(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "doc.txt")
	writeFile(t, root, "doc.txt", "one")
	engine, sink := newEngine(t)
	require.NoError(t, engine.WatchFile(path))

	got := awaitTarget(t, sink, path, func() { writeFile(t, root, "doc.txt", "two") })

	assert.Equal(t, event.FsChanged, got.Name)
	engine.UnwatchFile(path)
}

func TestEngine_ArrivalsSignalsANewFile(t *testing.T) {
	root := t.TempDir()
	engine, _ := newEngine(t)
	signals, err := engine.Arrivals(t.Context(), root)
	require.NoError(t, err)

	writeFile(t, root, "a.txt", "x")

	require.Eventually(t, func() bool { return len(signals) == 1 }, signalDeadline, touchInterval)
}

func TestEngine_RoundTrip(t *testing.T) {
	root := t.TempDir()
	engine, sink := newEngine(t)
	require.NoError(t, engine.Watch(root, "viewer", []string{"**/.git/**"}, nil))

	_, err := engine.WriteContent(t.Context(), root, "src/main.go", file.Replacement{Content: "package main\n"})
	require.NoError(t, err)
	require.NoError(t, engine.CreateDir(root, "docs"))
	require.NoError(t, engine.Copy(root, "src/main.go", "docs/copy.go"))
	require.NoError(t, engine.Rename(root, "docs/copy.go", "docs/moved.go"))
	got, err := engine.ReadContent(root, "docs/moved.go")
	require.NoError(t, err)
	nodes, treeErr := engine.Tree(root, "docs")
	require.NoError(t, treeErr)
	awaitTarget(t, sink, "viewer", func() { writeFile(t, root, "touch.txt", "x") })
	require.NoError(t, engine.Delete(root, "docs"))

	assert.Equal(t, "package main\n", got.Content)
	require.Len(t, nodes, 1)
	assert.Equal(t, "moved.go", nodes[0].Name)
	assert.NoDirExists(t, filepath.Join(root, "docs"))
}

func TestEngine_WatchHonoursIgnorePatterns(t *testing.T) {
	root := t.TempDir()
	engine, sink := newEngine(t)
	require.NoError(t, engine.Watch(root, "filtered", nil, []string{"*.log"}))
	require.NoError(t, engine.Watch(root, "open", nil, nil))
	seen := map[string]bool{}
	deadline := time.After(signalDeadline)
	tick := time.NewTicker(touchInterval)
	defer tick.Stop()

	for !seen["open"] {
		select {
		case sig := <-sink.signals:
			seen[sig.Target] = true
		case <-tick.C:
			writeFile(t, root, "a.log", "x")
		case <-deadline:
			require.FailNow(t, "no signal before the deadline")
		}
	}

	assert.False(t, seen["filtered"])
}

func recordBurst(
	t *testing.T,
	unnamed map[string]struct{},
	sig event.Signal,
) {
	t.Helper()
	if sig.Target == "folder" {
		assert.Equal(t, event.FsChanged, sig.Name)
		assert.Empty(t, string(sig.Payload))
		return
	}
	var change struct {
		Path string `json:"path"`
	}
	require.NoError(t, json.Unmarshal(sig.Payload, &change))
	delete(unnamed, change.Path)
}

func TestEngine_AFolderWatchNamesNoPathAndAnAppWatchNamesEveryPath(t *testing.T) {
	root := t.TempDir()
	engine, sink := newEngine(t)
	require.NoError(t, engine.Watch(root, "app", nil, nil))
	require.NoError(t, engine.WatchFolder(root, "folder", nil, nil))
	touch := func() { writeFile(t, root, "probe", time.Now().String()) }
	touch()
	awaitTarget(t, sink, "app", touch)
	assert.Empty(t, string(awaitTarget(t, sink, "folder", touch).Payload))
	names := []string{"f0", "f1", "f2", "f3", "f4", "f5", "f6", "f7"}
	unnamed := map[string]struct{}{}

	for _, name := range names {
		unnamed[name] = struct{}{}
		writeFile(t, root, name, "x")
	}

	deadline := time.After(signalDeadline)
	for len(unnamed) > 0 {
		recordBurst(t, unnamed, nextSignal(t, sink, nil, deadline, touch))
	}
}

func awaitPath(
	t *testing.T,
	sink *signalSink,
	path string,
) {
	t.Helper()
	deadline := time.After(signalDeadline)
	for !namesPath(t, nextSignal(t, sink, nil, deadline, nil), path) {
	}
}

func namesPath(
	t *testing.T,
	sig event.Signal,
	path string,
) bool {
	t.Helper()
	var change struct {
		Path string `json:"path"`
	}
	require.NoError(t, json.Unmarshal(sig.Payload, &change))
	return change.Path == path
}

func TestEngine_AReplacedWatchReportsWhatItHeld(t *testing.T) {
	root := t.TempDir()
	engine, sink := newEngine(t)
	require.NoError(t, engine.Watch(root, "k", nil, []string{"*.a"}))

	writeFile(t, root, "first.txt", "x")
	require.NoError(t, engine.Watch(root, "k", nil, []string{"*.b"}))

	awaitPath(t, sink, "first.txt")
}

type gitlinkCase struct {
	name     string
	relative bool
}

func (tc gitlinkCase) run(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "tree")
	gitDir := filepath.Join(base, "store")
	require.NoError(t, os.Mkdir(root, 0o700))
	require.NoError(t, os.Mkdir(gitDir, 0o700))
	link := gitDir
	if tc.relative {
		link = "../store"
	}
	writeFile(t, root, ".git", "gitdir: "+link+"\n")
	writeFile(t, gitDir, "HEAD", "ref: refs/heads/main\n")
	engine, sink := newEngine(t)
	require.NoError(t, engine.WatchFolder(root, "folder-1", nil, nil))

	sig := awaitTarget(t, sink, "folder-1", func() {
		writeFile(t, gitDir, "HEAD.lock", "ref: refs/heads/topic\n")
		require.NoError(t, os.Rename(filepath.Join(gitDir, "HEAD.lock"), filepath.Join(gitDir, "HEAD")))
	})

	assert.Equal(t, event.FsChanged, sig.Name)
}

func TestEngine_WatchFolderHearsTheHeadOfAGitDirElsewhere(t *testing.T) {
	cases := []gitlinkCase{
		{name: "linked worktree"},
		{name: "submodule", relative: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
