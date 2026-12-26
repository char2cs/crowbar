package adopt_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"
	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
)

type addFailure struct {
	name  string
	setup func(w *importworld.World)
}

func (c addFailure) run(t *testing.T) {
	w := importworld.NewWorld()
	c.setup(w)
	if _, err := addPath(w, importworld.RepoPath); !errors.Is(err, w.Boom) {
		t.Fatalf("err = %v", err)
	}
}

func TestAddFailures(t *testing.T) {
	tests := []addFailure{
		{name: "listing", setup: func(w *importworld.World) { w.ListErr = w.Boom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestAddRefusesANonRepository(t *testing.T) {
	w := importworld.NewWorld()
	_, err := addPath(w, "/work/plain")
	RequireRefusal(t, err, "not a git repository")
	if len(w.Keys()) != 0 {
		t.Fatalf("keys = %v", w.Keys())
	}
}

func TestAddSaysInPlainWordsThatAPathCannotBeOpened(t *testing.T) {
	w := importworld.NewWorld()
	w.TopErr = errors.New("process: resolve working directory: lstat: no such file")
	_, err := addPath(w, "/work/missing")
	RequireRefusal(t, err, "No folder at that path")
	if len(w.Warnings) != 1 || !strings.Contains(w.Warnings[0], "lstat: no such file") {
		t.Fatalf("warnings = %v", w.Warnings)
	}
}

func TestAddSaysThatABareRepositoryCannotBeImported(t *testing.T) {
	w := importworld.NewWorld()
	w.BarePath = "/work/bare.git"
	_, err := addPath(w, "/work/bare.git")
	RequireRefusal(t, err, "A bare repository has no files to work in. Import a clone of it.")
}

func TestAddRefusesATopLevelOutsideTheSpace(t *testing.T) {
	w := importworld.NewWorld()
	w.Tops["/work/sub"] = "/elsewhere"
	_, err := addPath(w, "/work/sub")
	RequireRefusal(t, err, "Not inside this Space")
}

func TestAddNeedsAKnownSpace(t *testing.T) {
	w := importworld.NewWorld()
	_, err := newAdder(w).Add(locale.Request{Space: "missing", Path: importworld.RepoPath})
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestAddReturnsAnExistingRepoUnchanged(t *testing.T) {
	w := importworld.NewWorld()
	w.Repo(t, "first")
	threads := len(w.Threads)
	reconciled := len(w.Reconciled)
	key, err := newAdder(w).Add(locale.Request{Space: importworld.Space, Path: importworld.RepoPath, Name: "second"})
	if err != nil || key != importworld.RepoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	if w.Get(importworld.RepoKey).Spec.Style.Label != "first" {
		t.Fatalf("label = %q", w.Get(importworld.RepoKey).Spec.Style.Label)
	}
	if len(w.Threads) != threads || len(w.Reconciled) != reconciled {
		t.Fatalf("threads = %v reconciled = %v", w.Threads, w.Reconciled)
	}
}

func TestAddResumesAnInterruptedImport(t *testing.T) {
	w := importworld.NewWorld()
	w.ThreadErr = w.Boom
	_, err := addPath(w, importworld.RepoPath)
	if !errors.Is(err, w.Boom) || w.Get(importworld.RepoKey).Spec.ForThread != nil {
		t.Fatalf("err = %v, spec = %+v", err, w.Get(importworld.RepoKey).Spec)
	}
	w.ThreadErr = nil
	w.Spaces = append(w.Spaces, locale.Space{ID: "space-2", Name: "Other", Root: "/work"})
	key, err := addPath(w, importworld.RepoPath)
	if err != nil || key != importworld.RepoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	if w.Get(importworld.RepoKey).Spec.ForThread == nil || len(w.Threads) != 1 {
		t.Fatalf("spec = %+v threads = %v", w.Get(importworld.RepoKey).Spec, w.Threads)
	}
}

func TestAddAdoptsTheThreadMintedBeforeAKill(t *testing.T) {
	path := importworld.RepoPath
	w := importworld.NewWorld()
	_, _ = w.Upsert(importworld.Space, record.Spec{Key: importworld.RepoKey, Path: &path}, 0)
	w.Threads = []string{importworld.RepoKey}
	key, err := addPath(w, importworld.RepoPath)
	if err != nil || key != importworld.RepoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	spec := w.Get(importworld.RepoKey).Spec
	forThread := spec.ForThread != nil && *spec.ForThread == "thread-1"
	if !forThread || len(w.Threads) != 1 {
		t.Fatalf("spec = %+v threads = %v", spec, w.Threads)
	}
}

func TestAddFailsWhenTheHomeThreadsCannotBeListed(t *testing.T) {
	w := importworld.NewWorld()
	w.ThreadListErr = w.Boom
	_, err := addPath(w, importworld.RepoPath)
	if !errors.Is(err, w.Boom) || len(w.Threads) != 0 {
		t.Fatalf("err = %v, threads = %v", err, w.Threads)
	}
}

type insideCase struct {
	name    string
	path    string
	refused bool
}

func (c insideCase) run(t *testing.T) {
	w := importworld.NewWorld()
	w.Tops[c.path] = c.path
	_, err := addPath(w, c.path)
	if c.refused {
		RequireRefusal(t, err, "Not inside this Space")
		return
	}
	if err != nil {
		t.Fatalf("err = %v", err)
	}
}

func TestAddPathMustBeInsideTheSpace(t *testing.T) {
	tests := []insideCase{
		{name: "the root", path: "/work"},
		{name: "below the root", path: "/work/app"},
		{name: "beside the root", path: "/workshop/app", refused: true},
		{name: "elsewhere", path: "/elsewhere/app", refused: true},
		{name: "above the root", path: "/", refused: true},
		{name: "a parent segment", path: "/work/../etc", refused: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
