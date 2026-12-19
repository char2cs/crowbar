package adopt_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rig"
)

type addFailure struct {
	name  string
	setup func(w *rig.World)
}

func (c addFailure) run(t *testing.T) {
	w := rig.NewWorld()
	c.setup(w)
	if _, err := w.Add(rig.RepoPath); !errors.Is(err, rig.ErrBoom) {
		t.Fatalf("err = %v", err)
	}
}

func TestAddFailures(t *testing.T) {
	tests := []addFailure{
		{name: "top level", setup: func(w *rig.World) { w.TopErr = rig.ErrBoom }},
		{name: "listing", setup: func(w *rig.World) { w.ListErr = rig.ErrBoom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestAddRefusesANonRepository(t *testing.T) {
	w := rig.NewWorld()
	_, err := w.Add("/work/plain")
	rig.RequireRefusal(t, err, "not a git repository")
	if len(w.Keys()) != 0 {
		t.Fatalf("keys = %v", w.Keys())
	}
}

func TestAddRefusesATopLevelOutsideTheSpace(t *testing.T) {
	w := rig.NewWorld()
	w.Tops["/work/sub"] = "/elsewhere"
	_, err := w.Add("/work/sub")
	rig.RequireRefusal(t, err, "Not inside this Space")
}

func TestAddNeedsAKnownSpace(t *testing.T) {
	w := rig.NewWorld()
	_, err := w.Adder().Add(locale.Request{Space: "missing", Path: rig.RepoPath})
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestAddReturnsAnExistingRepoUnchanged(t *testing.T) {
	w := rig.NewWorld()
	w.Repo(t, "first")
	threads := len(w.Threads)
	reconciled := len(w.Reconciled)
	key, err := w.Adder().Add(locale.Request{Space: rig.Space, Path: rig.RepoPath, Name: "second"})
	if err != nil || key != rig.RepoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	if w.Get(rig.RepoKey).Spec.Style.Label != "first" {
		t.Fatalf("label = %q", w.Get(rig.RepoKey).Spec.Style.Label)
	}
	if len(w.Threads) != threads || len(w.Reconciled) != reconciled {
		t.Fatalf("threads = %v reconciled = %v", w.Threads, w.Reconciled)
	}
}

func TestAddResumesAnInterruptedImport(t *testing.T) {
	w := rig.NewWorld()
	w.ThreadErr = rig.ErrBoom
	_, err := w.Add(rig.RepoPath)
	if !errors.Is(err, rig.ErrBoom) || w.Get(rig.RepoKey).Spec.ForThread != nil {
		t.Fatalf("err = %v, spec = %+v", err, w.Get(rig.RepoKey).Spec)
	}
	w.ThreadErr = nil
	w.Spaces = append(w.Spaces, locale.Space{ID: "space-2", Name: "Other", Root: "/work"})
	key, err := w.Add(rig.RepoPath)
	if err != nil || key != rig.RepoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	if w.Get(rig.RepoKey).Spec.ForThread == nil || len(w.Threads) != 1 {
		t.Fatalf("spec = %+v threads = %v", w.Get(rig.RepoKey).Spec, w.Threads)
	}
}

func TestAddAdoptsTheThreadMintedBeforeAKill(t *testing.T) {
	path := rig.RepoPath
	w := rig.NewWorld()
	_, _ = w.Upsert(rig.Space, folder.Spec{Key: rig.RepoKey, Path: &path}, 0)
	w.Threads = []string{rig.RepoKey}
	key, err := w.Add(rig.RepoPath)
	if err != nil || key != rig.RepoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	spec := w.Get(rig.RepoKey).Spec
	forThread := spec.ForThread != nil && *spec.ForThread == "thread-1"
	if !forThread || len(w.Threads) != 1 {
		t.Fatalf("spec = %+v threads = %v", spec, w.Threads)
	}
}

func TestAddFailsWhenTheHomeThreadsCannotBeListed(t *testing.T) {
	w := rig.NewWorld()
	w.ThreadListErr = rig.ErrBoom
	_, err := w.Add(rig.RepoPath)
	if !errors.Is(err, rig.ErrBoom) || len(w.Threads) != 0 {
		t.Fatalf("err = %v, threads = %v", err, w.Threads)
	}
}

type insideCase struct {
	name    string
	path    string
	refused bool
}

func (c insideCase) run(t *testing.T) {
	w := rig.NewWorld()
	w.Tops[c.path] = c.path
	_, err := w.Add(c.path)
	if c.refused {
		rig.RequireRefusal(t, err, "Not inside this Space")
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
