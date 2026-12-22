package adopt_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
)

type finishCase struct {
	name    string
	prepare func(w *importworld.World)
	wantErr bool
}

func (tc finishCase) run(t *testing.T) {
	w := importworld.NewWorld()
	tc.prepare(w)
	if _, err := addPath(w, importworld.RepoPath); (err != nil) != tc.wantErr {
		t.Fatalf("err = %v", err)
	}
	if !tc.wantErr && len(w.ReconciledKeys) == 0 {
		t.Fatal("repo was not reconciled after finishing")
	}
}

func TestFinisherMarksProtectsAndReconcilesTheRepo(t *testing.T) {
	cases := []finishCase{
		{name: "finishes", prepare: func(w *importworld.World) {}},
		{name: "upsert fails", prepare: func(w *importworld.World) { w.ThreadErr = w.Boom }, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
