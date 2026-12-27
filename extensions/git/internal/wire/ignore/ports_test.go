package ignore_test

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"
	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"

	surface "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	listing "github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"

	"go.bytecodealliance.org/cm"

	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/ignore/internal/badge"
)

var (
	_ badge.Index = hostfolder.Reader(nil)
	_ wire.Pusher = hostfolder.Reviser(nil)
)

type patternPush struct {
	space    string
	key      string
	patterns []string
}

type folders struct {
	listed  []spec.Folder
	pushed  []patternPush
	failure error
}

func (f *folders) List(space string) (
	listed []spec.Folder,
	err error,
) {
	return f.listed, f.failure
}

func (f *folders) SetIgnorePatterns(
	space string,
	key string,
	patterns []string,
) error {
	f.pushed = append(f.pushed, patternPush{space: space, key: key, patterns: patterns})
	return f.failure
}

func TestDepsDriveTheSyncerOverHostPorts(t *testing.T) {
	source := repoFolders()
	deps := wire.NewDeps(wire.Ports{
		Index:       source,
		Pusher:      source,
		Files:       disk{failure: problem.Error{Kind: problem.KindNotFound}},
		Git:         &git{result: cli.Result{ExitCode: 128}},
		Decorations: (&screen{}).imports(),
	})
	checkout := listing.Checkout{Key: "repo:/r", Root: "/r", Kind: listing.KindRepo, BadgeKey: "repo:/r"}
	if err := ignore.New(deps).Sync("space", checkout); err == nil {
		t.Fatal("sync of a checkout whose directory is missing succeeded")
	}
	deps.Runner = wire.NewRunner(&git{})
	if err := ignore.New(deps).Sync("space", checkout); err != nil {
		t.Fatalf("sync: %v", err)
	}
	want := []patternPush{{space: "space", key: "repo:/r", patterns: []string{"!/.git/", "!/.git/**"}}}
	if !reflect.DeepEqual(source.pushed, want) {
		t.Fatalf("pushed = %+v, want %+v", source.pushed, want)
	}
}

func repoFolders() *folders {
	return &folders{listed: []spec.Folder{{ID: "f1", Spec: spec.Spec{Key: "repo:/r"}}}}
}

type disk struct {
	content []byte
	entries []entry.Entry
	failure error
}

func (d disk) Read(
	path string,
	offset uint64,
	length uint32,
) (
	data []byte,
	err error,
) {
	return d.content, d.failure
}

func (d disk) ReadFile(path string) (
	content []byte,
	err error,
) {
	return d.content, d.failure
}

func (d disk) ReadDir(path string) (
	entries []entry.Entry,
	err error,
) {
	return d.entries, d.failure
}

func (d disk) Stat(path string) (
	item port.Entry,
	err error,
) {
	return port.Entry{}, d.failure
}

func (d disk) Remove(path string) error {
	return d.failure
}

type screen struct {
	sets    []shown
	clears  []shown
	failure *types.Error
}

func (s *screen) imports() surface.Imports {
	return surface.Imports{
		Release: handover.Free,
		Set: func(
			target witdecorations.Target,
			surfaceName string,
			items cm.List[witdecorations.Decoration],
		) outcome {
			s.sets = append(s.sets, shown{target: target, surface: surfaceName, items: items.Slice()})
			return s.settle()
		},
		Clear: func(
			target witdecorations.Target,
			surfaceName string,
		) outcome {
			s.clears = append(s.clears, shown{target: target, surface: surfaceName})
			return s.settle()
		},
	}
}

func (s *screen) settle() outcome {
	if s.failure != nil {
		return cm.Err[outcome](*s.failure)
	}
	return cm.OK[outcome](struct{}{})
}

type shown struct {
	target  witdecorations.Target
	surface string
	items   []witdecorations.Decoration
}

type outcome = cm.Result[witdecorations.Error, struct{}, witdecorations.Error]

type arrangement func(
	t *testing.T,
	root string,
)

type checkoutCase struct {
	name    string
	arrange arrangement
	hidden  []string
	shown   []string
}

func (tc checkoutCase) run(t *testing.T) {
	root := t.TempDir()
	command(t, root, "init", "-q", "-b", "main")
	tc.arrange(t, root)
	source := repoFolders()
	syncer := ignore.New(wire.NewDeps(wire.Ports{
		Index:       source,
		Pusher:      source,
		Files:       realFiles{},
		Git:         realGit{t: t},
		Decorations: (&screen{}).imports(),
	}))
	checkout := listing.Checkout{Key: "repo:/r", Root: root, Kind: listing.KindRepo, BadgeKey: "repo:/r"}
	status := command(t, root, "status", "--porcelain=v2", "--ignored", "-z")
	var reported []porcelain.Entry
	scan := porcelain.NewSnapshotScan(func(listed porcelain.Entry) { reported = append(reported, listed) })
	if _, err := scan.Write([]byte(status)); err != nil {
		t.Fatal(err)
	}
	checkout.IgnoredEntries = entriesOf(reported, porcelain.KindIgnored)
	checkout.UntrackedEntries = entriesOf(reported, porcelain.KindUntracked)

	if err := syncer.Sync("space", checkout); err != nil {
		t.Fatalf("sync: %v", err)
	}

	tc.require(t, source.pushed[0].patterns)
}

func entriesOf(
	entries []porcelain.Entry,
	kind porcelain.Kind,
) (
	paths []string,
) {
	for _, reported := range entries {
		if reported.Kind == kind {
			paths = append(paths, reported.Path)
		}
	}
	return paths
}

func write(
	t *testing.T,
	root string,
	name string,
	content string,
) {
	t.Helper()
	target := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func command(
	t *testing.T,
	root string,
	args ...string,
) (
	stdout string,
) {
	t.Helper()
	identity := []string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "protocol.file.allow=always"}
	result, err := realGit{t: t}.Run(root, append(identity, args...)...)
	if err != nil || result.ExitCode != 0 {
		t.Fatalf("git %v: %v %s", args, err, result.Stderr)
	}
	return result.Stdout
}

func commitAll(
	t *testing.T,
	root string,
) {
	t.Helper()
	command(t, root, "add", "-A")
	command(t, root, "commit", "-qm", "c")
}

type realGit struct {
	t *testing.T
}

func (g realGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	var stdout, stderr strings.Builder
	run := exec.CommandContext(g.t.Context(), "git", append([]string{"-C", dir}, args...)...)
	run.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	run.Stdout, run.Stderr = &stdout, &stderr
	err = run.Run()
	var failed *exec.ExitError
	if errors.As(err, &failed) {
		return cli.Result{Stderr: stderr.String(), ExitCode: failed.ExitCode()}, nil
	}
	return cli.Result{Stdout: stdout.String()}, err
}

type realFiles struct{ disk }

func (realFiles) ReadFile(path string) (
	content []byte,
	err error,
) {
	content, err = os.ReadFile(path)
	return content, unfound(err)
}

func (realFiles) Stat(path string) (
	item port.Entry,
	err error,
) {
	_, err = os.Stat(path)
	return port.Entry{}, unfound(err)
}

func unfound(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return problem.Error{Kind: problem.KindNotFound, Message: err.Error()}
	}
	return err
}

func (tc checkoutCase) require(
	t *testing.T,
	pushed []string,
) {
	t.Helper()
	for _, pattern := range tc.hidden {
		if !slices.Contains(pushed, pattern) {
			t.Errorf("%q is not pushed: %q", pattern, pushed)
		}
	}
	for _, name := range tc.shown {
		requireUnnamed(t, pushed, name)
	}
}

func requireUnnamed(
	t *testing.T,
	pushed []string,
	name string,
) {
	t.Helper()
	named := func(
		pattern string,
	) bool {
		return strings.Contains(pattern, name)
	}
	if slices.ContainsFunc(pushed, named) {
		t.Errorf("%q is named by a pattern: %q", name, pushed)
	}
}

func ignoredOnly(
	t *testing.T,
	root string,
) {
	t.Helper()
	write(t, root, ".gitignore", "*.log\n")
	write(t, root, "logs/a.log", "")
	commitAll(t, root)
}

func selfIgnoring(
	t *testing.T,
	root string,
) {
	t.Helper()
	write(t, root, "scratch/loose.txt", "")
	write(t, root, "scratch/venv/.gitignore", "*\n")
	write(t, root, "scratch/venv/x", "")
}

func withSubmodule(
	t *testing.T,
	root string,
) {
	t.Helper()
	library := t.TempDir()
	command(t, library, "init", "-q", "-b", "main")
	write(t, library, "deep/.gitignore", "out/\n")
	write(t, library, ".gitignore", "*.tmp\n")
	commitAll(t, library)
	command(t, root, "submodule", "add", "-q", library, "lib")
	commitAll(t, root)
}

func withNestedRepository(
	t *testing.T,
	root string,
) {
	t.Helper()
	write(t, root, "nested/.gitignore", "build/\n")
	write(t, root, "nested/sub/.gitignore", "*.o\n")
	command(t, filepath.Join(root, "nested"), "init", "-q", "-b", "main")
}

func withBrokenRepository(
	t *testing.T,
	root string,
) {
	t.Helper()
	write(t, root, ".gitignore", "*.log\n")
	write(t, root, "stale/.gitignore", "cache/\n")
	write(t, root, "stale/.git", "gitdir: /nonexistent\n")
}

func TestSyncOverARealCheckout(t *testing.T) {
	cases := []checkoutCase{
		{
			name:    "a folder that only holds ignored files stays visible",
			arrange: ignoredOnly,
			hidden:  []string{"*.log"},
			shown:   []string{"logs"},
		},
		{
			name:    "a folder that ignores itself keeps its files out",
			arrange: selfIgnoring,
			hidden:  []string{"/scratch/venv/**/*"},
		},
		{
			name:    "a submodule keeps its ignore files",
			arrange: withSubmodule,
			hidden:  []string{"/lib/**/*.tmp", "/lib/deep/**/out/"},
		},
		{
			name:    "an untracked repository inside keeps its ignore files",
			arrange: withNestedRepository,
			hidden:  []string{"/nested/**/build/", "/nested/sub/**/*.o"},
		},
		{
			name:    "a repository inside that git cannot open does not stop the rest",
			arrange: withBrokenRepository,
			hidden:  []string{"*.log", "/stale/**/cache/"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
