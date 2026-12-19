package repoimport_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
)

type addFailure struct {
	name  string
	setup func(w *world)
}

func (c addFailure) run(t *testing.T) {
	w := newWorld()
	c.setup(w)
	if _, err := w.add(repoPath); !errors.Is(err, errBoom) {
		t.Fatalf("err = %v", err)
	}
}

func TestAddFailures(t *testing.T) {
	tests := []addFailure{
		{name: "top level", setup: func(w *world) { w.topErr = errBoom }},
		{name: "listing", setup: func(w *world) { w.listErr = errBoom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestAddRefusesANonRepository(t *testing.T) {
	w := newWorld()
	_, err := w.add("/work/plain")
	requireRefusal(t, err, "not a git repository")
	if len(w.keys()) != 0 {
		t.Fatalf("keys = %v", w.keys())
	}
}

func TestAddRefusesATopLevelOutsideTheSpace(t *testing.T) {
	w := newWorld()
	w.tops["/work/sub"] = "/elsewhere"
	_, err := w.add("/work/sub")
	requireRefusal(t, err, "Not inside this Space")
}

func TestAddNeedsAKnownSpace(t *testing.T) {
	w := newWorld()
	_, err := w.service().Add(repoimport.Request{Space: "missing", Path: repoPath})
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestAddReturnsAnExistingRepoUnchanged(t *testing.T) {
	w := newWorld()
	w.repo(t, "first")
	threads := len(w.threads)
	reconciled := len(w.reconciled)
	key, err := w.service().Add(repoimport.Request{Space: space, Path: repoPath, Name: "second"})
	if err != nil || key != repoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	if w.get(repoKey).Spec.Style.Label != "first" {
		t.Fatalf("label = %q", w.get(repoKey).Spec.Style.Label)
	}
	if len(w.threads) != threads || len(w.reconciled) != reconciled {
		t.Fatalf("threads = %v reconciled = %v", w.threads, w.reconciled)
	}
}

func TestAddResumesAnInterruptedImport(t *testing.T) {
	w := newWorld()
	w.threadErr = errBoom
	_, err := w.add(repoPath)
	if !errors.Is(err, errBoom) || w.get(repoKey).Spec.ForThread != nil {
		t.Fatalf("err = %v, spec = %+v", err, w.get(repoKey).Spec)
	}
	w.threadErr = nil
	w.spaces = append(w.spaces, repoimport.Space{ID: "space-2", Name: "Other", Root: "/work"})
	key, err := w.add(repoPath)
	if err != nil || key != repoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	if w.get(repoKey).Spec.ForThread == nil || len(w.threads) != 1 {
		t.Fatalf("spec = %+v threads = %v", w.get(repoKey).Spec, w.threads)
	}
}

func TestAddAdoptsTheThreadMintedBeforeAKill(t *testing.T) {
	path := repoPath
	w := newWorld()
	_, _ = w.Upsert(space, record.Spec{Key: repoKey, Path: &path}, 0)
	w.threads = []string{repoKey}
	key, err := w.add(repoPath)
	if err != nil || key != repoKey {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	spec := w.get(repoKey).Spec
	forThread := spec.ForThread != nil && *spec.ForThread == "thread-1"
	if !forThread || len(w.threads) != 1 {
		t.Fatalf("spec = %+v threads = %v", spec, w.threads)
	}
}

func TestAddFailsWhenTheHomeThreadsCannotBeListed(t *testing.T) {
	w := newWorld()
	w.threadListErr = errBoom
	_, err := w.add(repoPath)
	if !errors.Is(err, errBoom) || len(w.threads) != 0 {
		t.Fatalf("err = %v, threads = %v", err, w.threads)
	}
}

type insideCase struct {
	name    string
	path    string
	refused bool
}

func (c insideCase) run(t *testing.T) {
	w := newWorld()
	w.tops[c.path] = c.path
	_, err := w.add(c.path)
	if c.refused {
		requireRefusal(t, err, "Not inside this Space")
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
