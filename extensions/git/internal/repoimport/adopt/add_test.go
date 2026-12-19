package adopt_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"
)

type addFailure struct {
	name  string
	setup func(w *rootfix.World)
}

func (c addFailure) run(t *testing.T) {
	w := rootfix.NewWorld()
	c.setup(w)
	if _, err := w.Add(rootfix.RepoPath); !errors.Is(err, rootfix.ErrBoom) {
		t.Fatalf("err = %v", err)
	}
}

func TestAddFailures(t *testing.T) {
	tests := []addFailure{
		{name: "top level", setup: func(w *rootfix.World) { w.TopErr = rootfix.ErrBoom }},
		{name: "listing", setup: func(w *rootfix.World) { w.ListErr = rootfix.ErrBoom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestAddRefusesANonRepository(t *testing.T) {
	w := rootfix.NewWorld()
	_, err := w.Add("/work/plain")
	rootfix.RequireRefusal(t, err, "not a git repository")
	if len(w.Keys()) != 0 {
		t.Fatalf("keys = %v", w.Keys())
	}
}

func TestAddRefusesATopLevelOutsideTheSpace(t *testing.T) {
	w := rootfix.NewWorld()
	w.Tops["/work/sub"] = "/elsewhere"
	_, err := w.Add("/work/sub")
	rootfix.RequireRefusal(t, err, "Not inside this Space")
}

func TestAddNeedsAKnownSpace(t *testing.T) {
	w := rootfix.NewWorld()
	_, err := w.Service().Add(locale.Request{Space: "missing", Path: rootfix.RepoPath})
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestAddReturnsAnExistingRepoUnchanged(t *testing.T) {
	w := rootfix.NewWorld()
	w.Repo(t, "first")
	threads := len(w.Threads)
	reconciled := len(w.Reconciled)
	key, err := w.Service().Add(locale.Request{Space: rootfix.Space, Path: rootfix.RepoPath, Name: "second"})
	if err != nil || key != rootfix.RepoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	if w.Get(rootfix.RepoKey).Spec.Style.Label != "first" {
		t.Fatalf("label = %q", w.Get(rootfix.RepoKey).Spec.Style.Label)
	}
	if len(w.Threads) != threads || len(w.Reconciled) != reconciled {
		t.Fatalf("threads = %v reconciled = %v", w.Threads, w.Reconciled)
	}
}

func TestAddResumesAnInterruptedImport(t *testing.T) {
	w := rootfix.NewWorld()
	w.ThreadErr = rootfix.ErrBoom
	_, err := w.Add(rootfix.RepoPath)
	if !errors.Is(err, rootfix.ErrBoom) || w.Get(rootfix.RepoKey).Spec.ForThread != nil {
		t.Fatalf("err = %v, spec = %+v", err, w.Get(rootfix.RepoKey).Spec)
	}
	w.ThreadErr = nil
	w.Spaces = append(w.Spaces, locale.Space{ID: "space-2", Name: "Other", Root: "/work"})
	key, err := w.Add(rootfix.RepoPath)
	if err != nil || key != rootfix.RepoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	if w.Get(rootfix.RepoKey).Spec.ForThread == nil || len(w.Threads) != 1 {
		t.Fatalf("spec = %+v threads = %v", w.Get(rootfix.RepoKey).Spec, w.Threads)
	}
}

func TestAddAdoptsTheThreadMintedBeforeAKill(t *testing.T) {
	path := rootfix.RepoPath
	w := rootfix.NewWorld()
	_, _ = w.Upsert(rootfix.Space, record.Spec{Key: rootfix.RepoKey, Path: &path}, 0)
	w.Threads = []string{rootfix.RepoKey}
	key, err := w.Add(rootfix.RepoPath)
	if err != nil || key != rootfix.RepoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	spec := w.Get(rootfix.RepoKey).Spec
	forThread := spec.ForThread != nil && *spec.ForThread == "thread-1"
	if !forThread || len(w.Threads) != 1 {
		t.Fatalf("spec = %+v threads = %v", spec, w.Threads)
	}
}

func TestAddFailsWhenTheHomeThreadsCannotBeListed(t *testing.T) {
	w := rootfix.NewWorld()
	w.ThreadListErr = rootfix.ErrBoom
	_, err := w.Add(rootfix.RepoPath)
	if !errors.Is(err, rootfix.ErrBoom) || len(w.Threads) != 0 {
		t.Fatalf("err = %v, threads = %v", err, w.Threads)
	}
}

type insideCase struct {
	name    string
	path    string
	refused bool
}

func (c insideCase) run(t *testing.T) {
	w := rootfix.NewWorld()
	w.Tops[c.path] = c.path
	_, err := w.Add(c.path)
	if c.refused {
		rootfix.RequireRefusal(t, err, "Not inside this Space")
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
