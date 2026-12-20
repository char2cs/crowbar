package rig_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rig"
)

func TestThreadViewCreatesTheHomeThread(t *testing.T) {
	w := rig.NewWorld()
	if _, err := w.Add(rig.RepoPath); err != nil {
		t.Fatal(err)
	}
	if len(w.Threads) != 1 {
		t.Fatalf("threads = %v", w.Threads)
	}
}

func TestThreadViewSurfacesListingFailures(t *testing.T) {
	w := rig.NewWorld()
	w.ThreadListErr = w.Boom
	if _, err := w.Add(rig.RepoPath); !errors.Is(err, w.Boom) {
		t.Fatalf("err = %v", err)
	}
}
