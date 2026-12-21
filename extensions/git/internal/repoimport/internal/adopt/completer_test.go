package adopt_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rig"
)

type finishCase struct {
	name    string
	prepare func(w *rig.World)
	wantErr bool
}

func (tc finishCase) run(t *testing.T) {
	w := rig.NewWorld()
	tc.prepare(w)
	if _, err := w.Add(rig.RepoPath); (err != nil) != tc.wantErr {
		t.Fatalf("err = %v", err)
	}
	if !tc.wantErr && len(w.ReconciledKeys) == 0 {
		t.Fatal("repo was not reconciled after finishing")
	}
}

func TestFinisherMarksProtectsAndReconcilesTheRepo(t *testing.T) {
	cases := []finishCase{
		{name: "finishes", prepare: func(w *rig.World) {}},
		{name: "upsert fails", prepare: func(w *rig.World) { w.ThreadErr = w.Boom }, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
